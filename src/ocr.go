package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"sort"
	"strings"
)

func (b *builder) picture(raw []byte, name string) {
	if !b.c.imageBudget() {
		return
	}
	cfg, _, e := image.DecodeConfig(bytes.NewReader(raw))
	if e != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		b.c.FailedImages++
		b.missing("손상된 이미지 또는 잘못된 크기")
		return
	}
	if !b.c.raster(cfg.Width, cfg.Height, b.c.Format == "image") {
		return
	}
	img, _, e := image.Decode(bytes.NewReader(raw))
	if e != nil {
		b.c.FailedImages++
		b.missing("그림 열기 실패")
		return
	}
	iw, ih := cfg.Width, cfg.Height
	k := min(1., 2000./float64(max(iw, ih)))
	w := max(32, int(math.Round(k*float64(iw)/32))*32)
	h := max(32, int(math.Round(k*float64(ih)/32))*32)
	gray := make([]byte, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			px := img.At(x*iw/w, y*ih/h)
			g := color.GrayModel.Convert(px).(color.Gray)
			_, _, _, a := px.RGBA()
			gray[y*w+x] = uint8(min(255, int(g.Y)+255-int(a>>8)))
		}
	}
	b.add(b.ocr(gray, w, h), name)
}

type box struct{ x, y, w, h, slope, cy float64 }

func boxes(m []byte, w, h int) ([]box, bool) {
	mask := make([]bool, len(m))
	var q []int
	var out []box
	for i, p := range m {
		if p >= 77 {
			mask[i] = true
			if i%w != 0 {
				mask[i-1] = true
			}
			if i >= w {
				mask[i-w] = true
				if i%w != 0 {
					mask[i-w-1] = true
				}
			}
		}
	}
	for i := range mask {
		if !mask[i] {
			continue
		}
		q = append(q[:0], i)
		mask[i] = false
		x0, x1, y0, y1 := w, 0, h, 0
		var sx, sy, sxx, sxy, sum float64
		for n := 0; n < len(q); n++ {
			pos := q[n]
			x, y := pos%w, pos/w
			x0 = min(x0, x)
			y0 = min(y0, y)
			x1 = max(x1, x)
			y1 = max(y1, y)
			sx += float64(x)
			sy += float64(y)
			sxx += float64(x * x)
			sxy += float64(x * y)
			sum += float64(m[pos])
			for j := max(0, y-1); j <= min(h-1, y+1); j++ {
				for k := max(0, x-1); k <= min(w-1, x+1); k++ {
					t := j*w + k
					if mask[t] {
						mask[t] = false
						q = append(q, t)
					}
				}
			}
		}
		n := float64(len(q))
		if x1-x0 < 3 || y1-y0 < 3 || n < 12 || sum/n < 76 {
			continue
		}
		sl := (n*sxy - sx*sy) / max(1., n*sxx-sx*sx)
		if math.Abs(sl) > .24 || x1-x0 < 2*(y1-y0) {
			sl = 0
		}
		top, bot := 1e8, -1e8
		for _, v := range q {
			y := float64(v/w) - sl*float64(v%w-x0)
			top = min(top, y)
			bot = max(bot, y)
		}
		dx, dy := float64(x1-x0), bot-top
		pad := dx * dy / max(1., dx+dy)
		out = append(out, box{float64(x0) - pad, top - pad - pad*sl, dx + 2*pad, dy + 2*pad, sl, float64(y0+y1) / 2})
		if len(out) > 1000 {
			return out[:1000], false
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].cy < out[j].cy })
	for i := 0; i < len(out); {
		j := i + 1
		for j < len(out) && out[j].cy-out[i].cy < min(16., out[i].h*.46) {
			j++
		}
		z := out[i:j]
		sort.Slice(z, func(u, v int) bool { return z[u].x < z[v].x })
		i = j
	}
	return out, true
}
func (b *builder) ocr(gray []byte, w, h int) (text string) {
	if !b.c.imageBudget() {
		return ""
	}
	b.c.OCR++
	// Track actual read outcomes. Completing all detected regions never grants publication.
	before := b.c.Uncertain
	defer func() {
		if recover() != nil {
			b.c.FailedImages++
			b.missing("OCR 처리 실패")
		}
	}()
	det := imageRun(true, append([]byte(nil), gray...), w, h, 1)
	lines, ok := boxes(det, w, h)
	if !ok {
		b.c.TruncatedImages++
		b.missing("그림 내 인식 구역 1천 개 초과")
	}
	if len(lines) == 0 {
		b.c.BlankImages++
		b.missing("그림에서 글자 미검출")
		return ""
	}
	text = b.readBoxes45(gray, w, h, lines)
	if len(strings.TrimSpace(text)) == 0 {
		b.c.BlankImages++
		b.missing("그림 내 판독된 문자 없음")
	} else if ok && before == b.c.Uncertain {
		b.c.RecognizedImages++
	}
	return text
}

type reading45 struct {
	Text  string
	Score float64
}

func recognize45(gray []byte, w, h int, a []box, retry bool) []reading45 {
	width := 320
	for _, v := range a {
		if retry {
			v = adjust45(v)
		}
		width = max(width, int(math.Ceil(v.w*48/v.h)))
	}
	width = min(width, 1280)
	data := bytes.Repeat([]byte{127}, len(a)*48*width)
	for j, r := range a {
		if retry {
			r = adjust45(r)
		}
		wide := min(width, int(math.Ceil(r.w*48/r.h)))
		for y := 0; y < 48; y++ {
			for x := 0; x < wide; x++ {
				u := (float64(x) + .5) * r.w / float64(wide)
				xx := min(float64(w-1), max(0., r.x+u))
				yy := min(float64(h-1), max(0., r.y+r.h*(float64(y)+.5)/48+r.slope*u))
				l, t := int(xx), int(yy)
				right, btm := min(w-1, l+1), min(h-1, t+1)
				dx, dy := xx-float64(l), yy-float64(t)
				data[(48*j+y)*width+x] = byte(math.Round((float64(gray[t*w+l])*(1-dx)+float64(gray[t*w+right])*dx)*(1-dy) + (float64(gray[btm*w+l])*(1-dx)+float64(gray[btm*w+right])*dx)*dy))
			}
		}
		if retry {
			boost45(data[48*j*width:48*(j+1)*width], width, wide)
		}
	}
	var rows []reading45
	check(json.Unmarshal(imageRun(false, data, width, 48, len(a)), &rows))
	if len(rows) != len(a) {
		panic("unexpected OCR result count")
	}
	return rows
}
