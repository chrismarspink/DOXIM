package vote

import _ "embed"

//go:embed weights.bin
var packed string
var frozen = func() *Weights {
	if len(packed) != K*N {
		panic("incomplete language votes")
	}
	w := new(Weights)
	for slot := range w {
		for k := range w[slot] {
			w[slot][k] = int8(packed[K*slot+k])
		}
	}
	return w
}()

func Assess(t string) Report { return frozen.Analyze(t) }
