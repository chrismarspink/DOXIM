package main

// One tensor inference per uncached window. The secondary score uses the same
// neural output and character features, so agreement is not independent evidence.
type KelEvidence struct {
	Grade string  `json:"grade"`
	C     float64 `json:"max_c"`
	S     float64 `json:"max_s"`
	O     float64 `json:"min_o"`
}

func (k *KelEvidence) add(p triple) {
	if k.Grade == "" {
		k.O = 1
	}
	k.C = max(k.C, p[0])
	k.S = max(k.S, p[1])
	k.O = min(k.O, p[2])
	k.Grade = "REVIEW"
	switch {
	case k.C >= .505:
		k.Grade = "C"
	case k.S >= .505:
		k.Grade = "S"
	case k.O >= .815:
		k.Grade = "O"
	}
}
func scoreWindow(t string, ids []int64) Score {
	p, raw, br, advice := logits(ids, t)
	label := string("CSO"[arg(p)])
	unk := 0
	for _, n := range ids {
		if n == 1 {
			unk++
		}
	}
	s := Score{advice: advice, Status: "ok", Label: label, P: p, Raw: raw, Branches: br}
	stop := func(k string) {
		s.Label = "REVIEW"
		if audit {
			s.Stops = append(s.Stops, k)
		}
	}
	if len(ids) < 3 {
		stop("short")
	}
	if unk*10 > len(ids) {
		stop("unknown10")
	}
	if label == "O" {
		if p[2] < .65 || raw[2] < .25 && p[2] < .90 {
			stop("lowO")
		}
		if caution.MatchString(t) {
			stop("caution")
		}
	} else if max(p[0], p[1]) < .42 {
		stop("lowCS")
	}
	return s
}
func refine(d *Decision, f *Facts, a *batchState, c *Coverage, complete, hazard bool) {
	k := a.kel
	if k.Grade != "" {
		d.Ko = &k
	}
	q, r := f.flags, f.scope
	pub := f.public || q.publication || q.rel.published || f.impact.publicPair || r.public
	if !pub || k.Grade != "O" || d.Candidate != "O" || q.sCue || r.catalog || f.uncertain || r.caution || q.rel.caution || q.attached || f.impact.reference || d.contextType != "" {
		d.safeProof = false
		d.trialOK = false
	}
	if !complete || hazard || aiMode != "full" || mode == "off" || d.Disposition != "REVIEW" || c.OCR != 0 || pub || q.attached || r.caution || q.rel.caution || q.objection || f.impact.reference || r.catalog || r.regulated || a.unknown || a.anyO || d.contextType != "" || c.Units != 1 {
		return
	}
	if d.Candidate != k.Grade || a.strongest != k.Grade {
		return
	}
	switch d.HoldReason {
	case "C_signal":
		if k.Grade != "C" || k.C < .67 || a.bestC < .80 || a.anyS || f.S || q.sProof || !(q.cCue || f.criticalHint) {
			return
		}
	case "opaque_review", "S_signal":
		if k.Grade != "S" || k.S < .80 || a.bestS < .80 || a.anyC || f.C || q.cCue || q.cProof || d.highConcern || f.impact.critical || f.criticalHint || !(q.sProof || f.S || a.hit || q.rel.person || q.rel.deal || r.person || f.pendingDetail && q.sCue && a.dualS) {
			return
		}
	default:
		return
	}
	d.settle(k.Grade)
	d.HoldReason = ""
	d.Explanation = append(d.Explanation, "보호 단서와 KoELECTRA 및 문자 결합 점수가 일치 · 전송 권한은 별도 확인")
}
