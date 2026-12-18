package main

import (
	"math"
	"regexp"
	"strings"
)

var sess uintptr
var labels []string

func initNer() {
	decode("labels.json", &labels)
	if len(labels) != 59 {
		panic("label mapping")
	}
	sess = loadModel("model_int8.onnx", inferenceThreads())
}

var attr = regexp.MustCompile("건강|진단|치료|질환|시술|수술|병명|진료|복용|입원|채무|체납|연체|장애|상환|보수|급여|불합격|평정|평가점수|징계|인사고과|점수|소득|보조금|대출|상담|진료비|신용|탈락|수당|수령|압류|월급|결격|질병|미납|거주|배상|검사결과|진료비|영수액")
var nerNeed = regexp.MustCompile("계좌|면허|여권|등록번호|카드번호|성명|피해자|신변|연락처|본명|전화|실명|이메일")
var publicContext = regexp.MustCompile("가명|강연|홍보|대변인|보도자료|익명|빈칸|공란|가상인물|입력예시|설명회|교육용|참여방법|발표자|예시문|예제|통계|제도안내|공개강좌")

type Span struct {
	kind       string
	start, end int
	score      float64
}

func entities(text string) ([]Span, bool) {
	ids, a, b := tokenize(text)
	return entitiesForTokens(ids, a, b)
}
func entitiesForTokens(ids []int64, a, b []int) ([]Span, bool) {
	if len(ids) != len(a) || len(a) != len(b) {
		return nil, false
	}
	if len(ids) == 0 || len(ids) > 510 {
		return nil, false
	}
	z := append(append([]int64{2}, ids...), 3)
	mask := make([]int64, len(z))
	for i := range mask {
		mask[i] = 1
	}
	shape := []int64{1, int64(len(z))}
	y := infer(sess, []Tensor{{name: "input_ids", data: z, dims: shape}, {name: "attention_mask", data: mask, dims: shape}}, []string{"logits"})[0]
	if len(y) != len(z)*len(labels) {
		panic("unexpected NER shape")
	}
	spans := []Span{}
	last := -2
	for i := range ids {
		xs := y[(i+1)*len(labels) : (i+2)*len(labels)]
		imax := 0
		for j, x := range xs {
			if x > xs[imax] {
				imax = j
			}
		}
		if imax == 0 {
			continue
		}
		sum := 0.
		for _, x := range xs {
			sum += math.Exp(float64(x - xs[imax]))
		}
		lab := strings.SplitN(labels[imax], "-", 2)
		if lab[0] == "I" && last == i-1 && len(spans) > 0 && spans[len(spans)-1].kind == lab[1] {
			q := &spans[len(spans)-1]
			q.end = b[i]
			q.score = min(q.score, 1/sum)
		} else {
			spans = append(spans, Span{lab[1], a[i], b[i], 1 / sum})
		}
		last = i
	}
	return spans, true
}
func private(text string) (hit, ambiguous bool) {
	ids, a, b := tokenize(text)
	return privateTokens(text, ids, a, b)
}
func privateTokens(text string, ids []int64, a, b []int) (hit, ambiguous bool) {
	spans, ok := entitiesForTokens(ids, a, b)
	if !ok {
		return false, true
	}
	t := []rune(text)
	for _, s := range spans {
		if s.score < .8 {
			continue
		}
		switch s.kind {
		case "ACCOUNT_NUMBER", "PASSPORT", "ALIEN_ID", "DRIVER_LICENSE", "RRN", "CARD_NUMBER":
			return true, false
		case "NAME":
			a, b := s.start, s.end
			for a > 0 && s.start-a < 45 && !strings.ContainsRune(".!?\n", t[a-1]) {
				a--
			}
			for b < len(t) && b-s.end < 45 && !strings.ContainsRune(".!?\n", t[b]) {
				b++
			}
			q := fold(string(t[a:b]))
			if attr.MatchString(q) {
				if publicContext.MatchString(q) {
					ambiguous = true
				} else {
					return true, false
				}
			}
		}
	}
	return
}
