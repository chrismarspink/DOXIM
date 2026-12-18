package main

import (
	"crypto/sha256"
	"doxim.local/ecm/notice"

	"fmt"
	"strings"
	"unicode/utf8"
)

type Score struct {
	advice        projection
	Raw           triple
	Stops         []string
	Status, Label string
	Branches      [2]string
	P             [3]float64
}

type opinion struct {
	advice                                projection
	ko                                    triple
	both                                  bool
	confidence                            float64
	raw                                   string
	label                                 string
	ran, ner, hit, weak, missing, unknown bool
	pause                                 []string
}
type saved struct{ windows, models, ner int }
type batchState struct {
	advice                                   projection
	kel                                      KelEvidence
	bestC, bestS, bestO                      float64
	dualC, dualS, allDualO, anyO, anyC, anyS bool
	rawVote                                  string
	blocks                                   map[[32]byte]saved
	memo                                     map[[32]byte]opinion
	strongest                                string
	weak, hit, miss, unknown                 bool
	replay                                   bool
	covered                                  int
}

func rank(v string) int {
	switch v {
	case "C":
		return 3
	case "S":
		return 2
	case "REVIEW":
		return 1
	}
	return 0
}
func evaluate(t string, ids []int64, forceNER bool) opinion {
	return inspectChunk(t, ids, nil, nil, forceNER, false)
}
func inspectChunk(t string, ids []int64, starts, ends []int, forceNER, selective bool) (op opinion) {
	defer func() {
		if recover() != nil {
			op.missing = true
		}
	}()
	if len(ids) == 0 {
		op.missing = true
		return
	}
	if !selective {
		classify48(t, ids, &op)
	}
	x := fold(t)
	for _, tok := range ids {
		if tok == 1 {
			op.unknown = true
			break
		}
	}
	if forceNER || mode == "all" || mode == "auto" && (attr.MatchString(x) || nerNeed.MatchString(x)) && (op.label != "C" && op.label != "S") {
		if sess == 0 {
			initNer()
		}
		if len(starts) == len(ids) && len(ends) == len(ids) {
			op.hit, op.weak = privateTokens(t, ids, starts, ends)
		} else {
			op.hit, op.weak = private(t)
		}
		op.ner = true
	}
	if selective && askContext(t, x, op) {
		classify48(t, ids, &op)
	}
	return
}
func (b *batchState) window(q string, c *Coverage) {
	q = canonicalSyllables(q)
	if len(q) == 0 || strings.TrimSpace(q) == "" {
		return
	}
	k := sha256.Sum256([]byte(q))
	z, ok := b.memo[k]
	if ok && b.replay && !z.ran {
		z = rescore48(q, z)
		if z.ran {
			c.KoRuns++
		}
		if !z.missing {
			b.memo[k] = z
		}
	} else if ok {
		c.Cached++
	} else {
		ids, starts, ends := tokenize(q)
		limit := min(510, 512-len(prefix)-5)
		if len(ids) > limit {
			u := []rune(q)
			// Split at a token boundary and overlap 32 model tokens. No model sees a truncated prefix as a complete document.
			offset := starts[limit]
			b.window(string(u[:offset]), c)
			b.window(string(u[starts[limit-32]:]), c)
			return
		}
		z = inspectChunk(q, ids, starts, ends, c.fullPrivacy, !b.replay && c.selective())
		if z.ner {
			c.NERRuns++
		}
		if z.ran {
			c.KoRuns++
		}
		if !z.missing && len(b.memo) < 8192 {
			b.memo[k] = z
		}
	}
	c.Windows++
	if z.ran {
		c.AIWindows++
		b.kel.add(z.ko)
		b.advice = z.advice
	}
	if z.ner {
		c.NERWindows++
	}
	if z.ran {
		if b.rawVote == "" || rank(z.raw) > rank(b.rawVote) {
			b.rawVote = z.raw
		}
		if z.raw != "O" || !z.both {
			b.allDualO = false
		}
		switch z.label {
		case "C":
			b.anyC = true
			b.bestC = max(b.bestC, z.confidence)
			b.dualC = b.dualC || z.both && z.confidence >= .80
		case "S":
			b.anyS = true
			b.bestS = max(b.bestS, z.confidence)
			b.dualS = b.dualS || z.both && z.confidence >= .80
		case "O":
			b.anyO = true
			b.bestO = min(b.bestO, z.confidence)
		}
	}
	b.weak = b.weak || z.weak
	b.hit = b.hit || z.hit
	b.miss = b.miss || z.missing
	b.unknown = b.unknown || z.unknown
	if b.strongest == "" || rank(z.label) > rank(b.strongest) {
		b.strongest = z.label
	}
}

// The parser owns a byte-complete view. Token windows are only a second, independent view.
func (b *batchState) run(text string, c *Coverage) {
	if aiMode == "rules" && mode == "off" {
		return
	}
	for pos := 0; pos < len(text); {
		end := min(len(text), pos+4096)
		if end < len(text) {
			if cut := strings.LastIndexByte(text[pos+2048:end], '\n'); cut >= 0 {
				end = pos + 2048 + cut + 1
			}
			for end > pos && !utf8.RuneStart(text[end]) {
				end--
			}
		}
		start := max(0, pos-384)
		for start > 0 && !utf8.RuneStart(text[start]) {
			start--
		}
		q := text[start:end]
		k := sha256.Sum256([]byte(q))
		if z, ok := b.blocks[k]; ok {
			c.Windows += z.windows
			c.AIWindows += z.models
			c.NERWindows += z.ner
			c.Cached += z.windows
		} else {
			prior := *c
			b.window(q, c)
			if !b.miss && len(b.blocks) < 8192 {
				b.blocks[k] = saved{c.Windows - prior.Windows, c.AIWindows - prior.AIWindows, c.NERWindows - prior.NERWindows}
			}
		}
		b.covered += end - pos
		pos = end
	}
}
func decide(doc []Unit, c *Coverage) Decision {
	f := Facts{seen: map[string]bool{}, memo: map[string]bool{}}
	l := ledger{index: map[string]*record{}}
	for _, u := range doc {
		f.read(u.text, u.place)
		l.read(u.text, u.place)
		c.Scanned += len(u.text)
		c.Read++
	}
	f.location = ""
	links := l.finish(&f, c)
	c.RulesComplete = c.Scanned == c.Text && c.Read == c.Units && !l.overflow
	ai := batchState{allDualO: true, bestO: 1, blocks: map[[32]byte]saved{}, memo: map[[32]byte]opinion{}}
	for _, u := range doc {
		ai.run(u.text, c)
	}
	if c.selective() {
		completeFocus48(&ai, &f, doc, c)
	}
	c.ModelComplete = aiMode == "full" && c.AIWindows == c.Windows && !ai.miss && c.Windows > 0 && ai.covered == c.Text
	c.NERComplete = mode != "off" && c.NERWindows == c.Windows && c.Windows > 0 && !ai.miss && ai.covered == c.Text
	if c.Probe {
		c.NotClassified = c.Windows - c.AIWindows
		c.warn("선택 호출 실험 전용 · 운영 판정 및 외부 전송에 사용 금지")
	}
	if ai.miss {
		c.warn("AI 입력 또는 실행 실패 구간 · 공개 보류")
	}
	if ai.unknown {
		c.warn("모델 사전에 없는 토큰 포함 · 원문 규칙 검사 병행")
	}
	if aiMode == "rules" {
		c.warn("규칙 전용 검사 · 공개 보류")
	}
	if gradeOnly {
		return observed68(&f, &ai, c, doc)
	}
	d := Decision{Explanation: f.why, Links: links, Model: ai.strongest, NER: c.NERWindows > 0}
	// This optional support must refer to the entire copy. No summary of
	// multi-window material may be treated as a whole-document vector.
	if c.Windows == 1 && c.Units == 1 && c.ModelComplete && c.NERComplete && c.SourceComplete && c.RulesComplete && c.OCR == 0 && c.Decoded == 0 && (c.Format == "jsonl" || c.Format == "text") && !ai.miss && !ai.unknown && !ai.weak && mode == "all" {
		d.Projection = &ai.advice
	}
	d.nominate("REVIEW")
	if f.C {
		d.nominate("C")
	} else if ai.strongest == "C" {
		d.nominate("C")
		d.Explanation = append(d.Explanation, "문맥 모델 C 추천 · 근거 확인 필요")
	} else if f.S {
		d.nominate("S")
	} else if ai.strongest == "S" {
		d.nominate("S")
		d.Explanation = append(d.Explanation, "문맥 모델 S 추천 · 근거 확인 필요")
	} else if ai.hit {
		d.nominate("S")
		d.Explanation = append(d.Explanation, "개인 식별값 또는 이름과 같은 문장에 연결된 민감 속성 감지")
	} else if f.block || f.risk || f.conflict || f.uncertain || ai.weak || ai.miss || !c.ModelComplete || ai.unknown || ai.strongest == "REVIEW" {
		d.Explanation = append(d.Explanation, "보호 단서·판독 상태 또는 근거 귀속 확인 필요")
	} else if f.public {
		d.nominate("O")
		d.Explanation = append(d.Explanation, "공개 자료 후보 · 승인 원본 대조 필요")
	} else {
		d.Explanation = append(d.Explanation, "공개 근거 부족")
	}
	if !f.block && !f.conflict && !ai.weak && !ai.miss && !ai.unknown && (f.C && d.Candidate == "C" || f.S && d.Candidate == "S" && !f.uncertain) {
		d.settle(d.Candidate)
	}
	if len(links) > 0 {
		d.Explanation = append(d.Explanation, fmt.Sprintf("식별자로 연결한 근거 %d건 · links 참조", c.LinkCount))
	}
	// A local subject-object-event record may fill a missing section cue only.
	// Never change an earlier protective finding, the grade or an external grant here.
	if len(doc) == 1 && c.Units == 1 && c.OCR == 0 && c.Decoded == 0 &&
		(c.Format == "text" || c.Format == "jsonl") && c.SourceComplete && c.RulesComplete &&
		c.NERComplete && c.ModelComplete && !f.block && !f.risk && !f.conflict && !f.uncertain &&
		!f.C && !f.S && !f.publication.veto && !f.publication.personal && (ai.kel.Grade == "O" || ai.kel.Grade == "REVIEW") &&
		!ai.hit && !ai.miss && !ai.weak && !ai.unknown && !ai.anyC && !ai.anyS &&
		!f.scope.caution && !f.flags.objection && !f.flags.attached {
		d.Notices = bindNotices(doc[0].text)
		// A recognized relation is useful context even on a model abstention.
		// Only expose it to the existing publication gate on agreement.
		if ai.kel.Grade == "O" && ai.allDualO && ai.strongest == "O" {
			if f.scope.unbound || strings.ContainsAny(doc[0].text, "「:：.。") {
				if link, changed := notice.Analyze(doc[0].text); !changed && link.Attribute != "" {
					f.scope.detailBound = true
					if link.Form != "" && len(d.Notices) == 0 {
						d.Notices = []publicRelation{{Sentence: link.From, Actor: link.Publisher, Object: link.Object, Channel: link.Channel, Event: link.Action}}
					}
				}
			}
			f.scope.notices = d.Notices
		}
	}
	d = resolve(d, &f, &ai, c)
	d.guardAgency(&f)
	d.checkpoint("agency")
	d.recoverPublic(&f, &ai, c)
	d.checkpoint("publication")
	d.collectSupport(&f, &ai)
	d.generalNotice58(&f, &ai, c, doc)
	d.civicNotice(&f, &ai, c, doc)
	d.checkpoint("general_information")
	receipt := pack
	receipt.Units = f.knowledgeUnits
	for _, id := range d.support.Rules {
		if strings.HasPrefix(id, "shared:") || strings.HasPrefix(id, "supplement:") {
			receipt.Findings = append(receipt.Findings, id)
		}
	}
	d.Knowledge = &receipt
	if !receipt.Valid(agency, baseDiagnostic, c.Units) {
		c.RulesComplete = false
		c.warn("지식 적용 범위 확인 실패")
	}
	return d
}
