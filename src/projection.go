package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"math"
)

// Only the character projection is used. Reuse the existing normalized
// sparse features, with no second tokenization or neural inference.
//
//go:embed contrast.bin
var riskVector []byte

const lexicalWidth = 95256
const wordCount = 95000

type projection struct {
	Risk     float64 `json:"risk"`
	Severity float64 `json:"severity"`
}

var contrastWeights = func() [4]float64 {
	d := sha256.Sum256(riskVector)
	if hex.EncodeToString(d[:]) != "f21abf1f49030fe562518247dbcf23b584ccdea08f9ce5408ab023613b877ce2" || len(riskVector) != 40+2*lexicalWidth || string(riskVector[:4]) != "DXP1" || binary.LittleEndian.Uint32(riskVector[4:8]) != lexicalWidth {
		panic("invalid local risk projection")
	}
	var b [4]float64
	for i := range b {
		b[i] = math.Float64frombits(binary.LittleEndian.Uint64(riskVector[8+8*i:]))
	}
	return b
}()

func projectRisk(ids []int, w []float64, length float64) projection {
	var a, b float64
	for i, k := range ids {
		if k < 0 || k >= wordCount {
			panic("feature reference")
		}
		a += w[i] * float64(int8(riskVector[40+k]))
		b += w[i] * float64(int8(riskVector[40+k+lexicalWidth]))
	}
	return projection{contrastWeights[0] + a*contrastWeights[2]/length, contrastWeights[1] + b*contrastWeights[3]/length}
}
