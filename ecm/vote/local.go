package vote

import (
	"math"
	"unicode"
)

// Local records the strongest contrary evidence on overlapping runs. Unit
// offsets count normalized letters, not bytes or tokens of the source file.
// Recompute the last character's 2..4-grams once. Prefix totals in a ring
// give all window sums in constant space. This is not a probability.
type Local struct {
	C, S, AgainstOpen          float64
	StrongC, StrongS, Contrary int
	Letters                    int
	Neighbors                  [3]float64
}
type prefix struct {
	v Vector
	n int
}

func LocalEvidence(t string) Local { return frozen.local(t) }
func (p *Weights) local(t string) Local {
	var b [49]prefix
	var total prefix
	var prev [4]uint32
	var last rune
	var l int
	var out Local
	for _, r := range t {
		switch {
		case r >= '가' && r <= '힣':
		case unicode.IsSpace(r) || unicode.Is(unicode.Cf, r):
			continue
		case unicode.IsDigit(r):
			r = '0'
		case unicode.IsLetter(r):
			r = 'A'
		default:
			last = 0
			l = 0
			continue
		}
		if (r == '0' || r == 'A') && last == r {
			continue
		}
		last = r
		l = min(4, l+1)
		for i := l - 1; i > 0; i-- {
			prev[i] = prev[i-1]*16777619 ^ uint32(r)
			h := prev[i] * 2654435761
			pos := (h ^ (h >> 16)) & (N - 1)
			for k, w := range p[pos] {
				total.v[k] += float64(w)
			}
			total.n++
		}
		prev[0] = uint32(r) ^ 2166136261
		out.Letters++
		end := out.Letters
		for size, width := range [...]int{12, 24, 48} {
			if end < width {
				break
			}
			old := b[(end-width)%len(b)]
			n := total.n - old.n
			if n < width {
				continue
			}
			inv := 1 / math.Sqrt(float64(n))
			c, s, o := total.v[0]-old.v[0], total.v[1]-old.v[1], total.v[2]-old.v[2]
			if f := (c - max(s, o)) * inv; f > out.C {
				out.C = f
				out.StrongC = end
			}
			if f := (s - max(c, o)) * inv; f > out.S {
				out.S = f
				out.StrongS = end
			}
			out.Neighbors[size] = max(out.Neighbors[size], (max(c, s)-o)*inv)
			if f := (max(c, s) - o) * inv; f > out.AgainstOpen {
				out.AgainstOpen = f
				out.Contrary = end
			}
		}
		b[end%len(b)] = total
	}
	return out
}
