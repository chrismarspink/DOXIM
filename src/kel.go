package main

import (
	"encoding/binary"
	"golang.org/x/text/unicode/norm"
	"math"
	"regexp"
	"strings"

	"unicode"
)

const prompt = "다음 공공기관 문서의 보안 등급(C 기밀 / S 민감 / O 공개)을 판정한다.\n[문서]\n"

var terms, vocab map[string]int
var chars []string
var weights []float64
var prefix []int64
var kelSess, detSess, recSess uintptr
var caution = regexp.MustCompile("비공개|대외비|사내\\s*한|미공개|기밀\\s*등급|공개\\s*금지")

func setup() {
	decode("terms.json", &terms)
	decode("vocab.json", &vocab)
	if active.Images > 0 {
		decode("chars.json", &chars)
	}
	raw := read("weights.bin")
	if len(terms) != 95000 || (active.Images > 0 && len(chars) != 11947) || len(raw) != 380786*4 {
		panic("bad data")
	}
	for i := 0; i < len(raw); i += 4 {
		weights = append(weights, float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[i:]))))
	}
	ids, _, _ := tokenize(prompt)
	prefix = append([]int64{2}, ids...)
	initRuntime()
	kelSess = loadModel("kel.onnx", inferenceThreads())
}
func splitChar(r rune) bool {
	return (r >= 33 && r <= 47) || (r >= 58 && r <= 64) || (r >= 91 && r <= 96) || (r >= 123 && r <= 126) || unicode.IsPunct(r) || unicode.Is(unicode.Han, r)
}
func tokenize(s string) ([]int64, []int, []int) {
	u := []rune(s)
	var ids []int64
	var a, b []int
	for i := 0; i < len(u); {
		c := u[i]
		if c == '\uFFFD' || unicode.IsSpace(c) || unicode.IsControl(c) || unicode.Is(unicode.Cf, c) {
			i++
			continue
		}
		if c == '[' {
			matched := false
			for _, tag := range []string{"[UNK]", "[CLS]", "[SEP]", "[PAD]", "[MASK]"} {
				if i+len(tag) <= len(u) && string(u[i:i+len(tag)]) == tag {
					ids = append(ids, int64(vocab[tag]))
					a = append(a, i)
					i += len(tag)
					b = append(b, i)
					matched = true
					break
				}
			}
			if matched {
				continue
			}
		}
		j := i + 1
		if !splitChar(c) {
			for j < len(u) && !splitChar(u[j]) && !unicode.IsSpace(u[j]) && !unicode.IsControl(u[j]) && !unicode.Is(unicode.Cf, u[j]) && u[j] != '\uFFFD' {
				j++
			}
		}
		before := len(ids)
		ok := j-i <= 100
		for p := i; ok && p < j; {
			hit := false
			for z := j; z > p; z-- {
				w := string(u[p:z])
				if p > i {
					w = "##" + w
				}
				if id, yes := vocab[w]; yes {
					ids = append(ids, int64(id))
					a = append(a, p)
					b = append(b, z)
					p = z
					hit = true
					break
				}
			}
			ok = hit
		}
		if !ok {
			ids = append(ids[:before], 1)
			a = append(a[:before], i)
			b = append(b[:before], j)
		}
		i = j
	}
	return ids, a, b
}

type triple [3]float64

func arg(p triple) int {
	j := 0
	for i, t := range p {
		if t > p[j] {
			j = i
		}
	}
	return j
}
func soft(p triple) triple {
	var s float64
	m := p[arg(p)]
	for j, x := range p {
		p[j] = math.Exp(x - m)
		s += p[j]
	}
	for i := range p {
		p[i] /= s
	}
	return p
}
func clean(s string) []rune {
	var r []rune
	space, num := false, false
	for _, x := range strings.ToLower(norm.NFKC.String(s)) {
		if unicode.IsSpace(x) {
			space = len(r) > 0
			num = false
			continue
		}
		if space {
			r = append(r, ' ')
			space = false
		}
		if unicode.IsDigit(x) {
			if num {
				continue
			}
			num = true
			x = '0'
		} else {
			num = false
		}
		r = append(r, x)
	}
	return r
}
func logits(part []int64, text string) (triple, triple, [2]string, projection) {
	z := append(append(append([]int64{}, prefix...), part...), 3)
	mask := make([]int64, len(z))
	for i := range mask {
		mask[i] = 1
	}
	shape := []int64{1, int64(len(z))}
	rows := infer(kelSess, []Tensor{{name: "input_ids", data: z, dims: shape}, {name: "attention_mask", data: mask, dims: shape}}, []string{"logits", "embedding"})
	if len(rows[0]) != 3 || len(rows[1]) != 256 {
		panic("kel output")
	}
	var base, d, l, m triple
	var norm2 float64
	for _, v := range rows[1] {
		norm2 += float64(v) * float64(v)
	}
	norm2 = max(math.Sqrt(norm2), 1e-6)
	counts := map[int]int{}
	indices := []int{}
	u := clean(text)
	for k := 2; k <= 4; k++ {
		for i := 0; i+k <= len(u); i++ {
			if id, ok := terms[string(u[i:i+k])]; ok {
				if counts[id] == 0 {
					indices = append(indices, id)
				}
				counts[id]++
			}
		}
	}
	w := weights
	features := make([]float64, len(indices))
	var denom float64
	for i, id := range indices {
		features[i] = (1 + math.Log(float64(counts[id]))) * w[285783+id]
		denom += features[i] * features[i]
	}
	denom = max(math.Sqrt(denom), 1e-8)
	for j := 0; j < 3; j++ {
		base[j] = float64(rows[0][j]) / 2.145
		d[j] = w[777+j]
		l[j] = w[285780+j]
		for i, x := range rows[0] {
			d[j] += float64(x) / 2.145 * w[i*3+j]
		}
		for i, x := range rows[1] {
			d[j] += float64(x) / norm2 * w[9+i*3+j]
		}
		for i, id := range indices {
			l[j] += features[i] / denom * w[780+id*3+j]
		}
	}
	base = soft(base)
	for i := range m {
		m[i] = w[380783]*d[i] + w[380784]*l[i] + w[380785]*math.Log(max(base[i], 1e-6))
	}
	return soft(m), base, [2]string{string("CSO"[arg(d)]), string("CSO"[arg(l)])}, projectRisk(indices, features, denom)
}
