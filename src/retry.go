package main

import (
	"strings"
	"unicode/utf8"
)

var retryOCR = true

// Make the second crop slightly tighter vertically. Do not synthesize missing glyphs.
func adjust45(r box) box {
	r.y += .095 * r.h
	r.h *= .81
	return r
}
func boost45(p []byte, stride, wide int) {
	var bins [256]int
	for y := 0; y < 48; y++ {
		for _, v := range p[y*stride : y*stride+wide] {
			bins[v]++
		}
	}
	n := 48 * wide
	lo, hi := 0, 255
	for s := 0; lo < 254 && s+bins[lo] < n/20; lo++ {
		s += bins[lo]
	}
	for s := 0; hi > 1 && s+bins[hi] < n/25; hi-- {
		s += bins[hi]
	}
	if hi-lo < 22 {
		return
	}
	for y := 0; y < 48; y++ {
		for x := 0; x < wide; x++ {
			i := y*stride + x
			p[i] = byte(min(255, max(0, (int(p[i])-lo)*255/(hi-lo))))
		}
	}
}
func better45(a, b reading45) bool {
	if strings.TrimSpace(b.Text) == "" || strings.ContainsAny(b.Text, "□�") || b.Score < .86 || b.Score < a.Score+.065 {
		return false
	}
	n, m := utf8.RuneCountInString(a.Text), utf8.RuneCountInString(b.Text)
	if n > 0 && (m*4 < n*3 || m > n*2+2) {
		return false
	}
	return true
}
func (b *builder) readBoxes45(gray []byte, w, h int, lines []box) string {
	c := b.c
	c.Boxes += len(lines)
	rows := make([]reading45, 0, len(lines))
	var weak []int
	for off := 0; off < len(lines); off += 6 {
		for _, r := range recognize45(gray, w, h, lines[off:min(off+6, len(lines))], false) {
			if r.Score < .89 || strings.TrimSpace(r.Text) == "" || strings.ContainsAny(r.Text, "□�") {
				weak = append(weak, len(rows))
			}
			rows = append(rows, r)
		}
	}
	if retryOCR && len(weak) > 0 {
		limit := min(len(weak), 32, max(0, 192-c.Retries))
		if limit < len(weak) {
			c.warn("선택 재판독 한도 도달 · 최초 판독과 검토 유지")
		}
		for off := 0; off < limit; off += 6 {
			idx := weak[off:min(off+6, limit)]
			a := make([]box, len(idx))
			for j, i := range idx {
				a[j] = lines[i]
			}
			c.Retries += len(idx)
			for j, r := range safelyRetry45(gray, w, h, a) {
				i := idx[j]
				orig := rows[i]
				if !better45(orig, r) {
					continue
				}
				if orig.Text != r.Text {
					c.Changed++
					// Retain the original as separate evidence. Neither reading is authorization to publish.
					if strings.TrimSpace(orig.Text) != "" {
						b.add(orig.Text, "재판독 전 근거")
					}
				}
				rows[i] = r
			}
		}
	}
	var sb strings.Builder
	for _, r := range rows {
		if !(r.Score >= .8 && r.Score <= 1) || strings.TrimSpace(r.Text) == "" || strings.ContainsAny(r.Text, "□�") {
			c.Uncertain++
			b.missing("낮은 OCR 신뢰도")
		}
		sb.WriteString(r.Text)
		sb.WriteByte('\n')
	}
	return sb.String()
}
func safelyRetry45(gray []byte, w, h int, a []box) (rows []reading45) {
	defer func() {
		if recover() != nil {
			rows = nil
		}
	}()
	return recognize45(gray, w, h, a, true)
}

func (c *Coverage) finishOCR45() {
	if c.Exclusion != nil || c.OCR == 0 && c.FailedImages == 0 && c.Format != "image" {
		return
	}
	switch {
	case c.FailedImages > 0 || c.OCR == 0:
		c.OCRStatus = "processing_error"
	case c.BlankImages > 0:
		c.OCRStatus = "no_text"
	case c.TruncatedImages > 0:
		c.OCRStatus = "truncated"
	case c.Uncertain > 0:
		c.OCRStatus = "low_confidence"
	case c.RecognizedImages != c.OCR || c.Boxes < c.OCR:
		c.OCRStatus = "processing_error"
	default:
		c.OCRStatus = "recognized"
		return
	}
	c.SourceComplete = false
}

// A complete extraction is neither detection of all possible text nor an export grant.
func (c Coverage) rasterProblem() bool {
	if c.FailedImages != 0 || c.Uncertain != 0 || c.TruncatedImages != 0 || c.BlankImages != 0 {
		return true
	}
	if c.OCR == 0 {
		return c.Format == "image" || c.OCRStatus != ""
	}
	return c.OCRStatus != "recognized" || c.RecognizedImages != c.OCR || c.Boxes < c.OCR
}
