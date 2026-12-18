// Package vote is a small, local second opinion. No grading or access rights.
package vote

import (
	"math"
	"strings"
	"unicode"
)

const N = 1 << 16
const K = 3
const Labels = "CSO"

type Vector [K]float64
type Field struct {
	Slot  int
	Value float64
}
type Weights [N][K]int8

// Short overlapping character features. Normalize numbers and Latin runs so
// the feature file cannot be a lookup table for identifiers or dates.
func Features(t string) []Field {
	m := map[int]int{}
	a := make([]Field, 0, 256)
	var prev [4]uint32
	length := 0
	var last rune
	for _, r := range t {
		switch {
		case r >= '가' && r <= '힣':
		case unicode.IsSpace(r):
			continue
		case unicode.IsDigit(r):
			r = '0'
		case unicode.IsLetter(r):
			r = 'A'
		default:
			last = 0
			length = 0
			continue
		}
		if (r == '0' || r == 'A') && last == r {
			continue
		}
		last = r
		if length < 4 {
			length++
		}
		for i := length - 1; i > 0; i-- {
			prev[i] = prev[i-1]*16777619 ^ uint32(r)
			u := prev[i] * 2654435761
			x := int((u ^ (u >> 16)) & (N - 1))
			if k, ok := m[x]; ok {
				a[k].Value = min(2, a[k].Value+0.25)
			} else {
				m[x] = len(a)
				a = append(a, Field{x, 1})
			}
		}
		prev[0] = uint32(r) ^ 2166136261
	}
	norm := 0.0
	for _, q := range a {
		norm += q.Value * q.Value
	}
	if norm > 0 {
		inv := 1 / math.Sqrt(norm)
		for i := range a {
			a[i].Value *= inv
		}
	}
	return a
}

func (p *Weights) Read(s string) Vector {
	var v Vector
	for _, e := range Features(s) {
		for k, w := range p[e.Slot] {
			v[k] += float64(w) * e.Value
		}
	}
	return v
}

func (v Vector) Margin() (string, float64) {
	best := 0
	for j := 1; j < K; j++ {
		if v[j] > v[best] {
			best = j
		}
	}
	second := math.Inf(-1)
	for j := 0; j < K; j++ {
		if j != best && v[j] > second {
			second = v[j]
		}
	}
	return Labels[best : best+1], v[best] - second
}

// A document vote is reported beside all individual sentence votes. An
// unrelated record in the middle or tail must not be averaged away.
type Report struct {
	Grade     string
	Lead      float64
	MinO      float64
	MostC     float64
	MostS     float64
	Sentences int
	Short     bool
}

func (p *Weights) Analyze(t string) Report {
	g, b := p.Read(t).Margin()
	r := Report{Grade: g, Lead: b, MinO: 1e6, MostC: -1e6, MostS: -1e6}
	for _, s := range strings.FieldsFunc(t, func(c rune) bool { return strings.ContainsRune("。.!?？！;；\r\n\u2028\u2029|", c) }) {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		r.Sentences++
		n := 0
		for _, c := range s {
			if c >= '가' && c <= '힣' {
				n++
			}
		}
		if n < 7 {
			r.Short = true
		}
		a := p.Read(s)
		r.MinO = min(r.MinO, a[2]-max(a[1], a[0]))
		r.MostC = max(r.MostC, a[0]-max(a[2], a[1]))
		r.MostS = max(r.MostS, a[1]-max(a[0], a[2]))
	}
	return r
}
