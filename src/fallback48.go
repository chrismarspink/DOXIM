package main

// The first pass is diagnostic. A skipped classifier call never counts as
// full model coverage, even if a protective rule already matched.
func classify48(t string, ids []int64, op *opinion) {
	if aiMode == "full" {
		y := scoreWindow(t, ids)
		op.ko = y.Raw
		op.advice = y.advice
		if y.Status != "ok" {
			op.missing = true
		} else {
			op.label = y.Label
			if audit && y.Label == "REVIEW" {
				op.pause = y.Stops
			}
			winner := arg(triple(y.P))
			op.raw = string("CSO"[winner])
			op.confidence = y.P[winner]
			op.both = y.Branches == [2]string{op.raw, op.raw}
			op.ran = true
		}
	}
}

func rescore48(q string, z opinion) (out opinion) {
	out = z
	defer func() {
		if recover() != nil {
			out.missing = true
		}
	}()
	ids, _, _ := tokenize(q)
	if len(ids) == 0 || len(ids) > min(510, 512-len(prefix)-5) {
		out.missing = true
		return
	}
	classify48(q, ids, &out)
	return
}

// A disagreement cannot be settled by discarding the unobserved context.
// Both classifier branches share features; agreement is not independent proof.
func (b *batchState) needsRest48(f *Facts, c *Coverage) string {
	switch {
	case b.miss || b.covered != c.Text || c.NERWindows != c.Windows || c.Windows == 0:
		return "incomplete"
	case c.AIWindows == c.Windows:
		return ""
	case c.AIWindows == 0:
		return "no_selection"
	case f.block || f.conflict || f.uncertain || c.FragmentWarning || c.LinkCount > 24:
		return "unresolved_evidence"
	case b.unknown || b.weak || b.anyO || f.public || f.publication.veto || f.flags.attached:
		return "mixed_context"
	case f.C && !f.S && b.dualC && b.kel.Grade == "C" && !b.anyS:
		return ""
	case f.S && !f.C && !f.criticalHint && b.dualS && b.kel.Grade == "S" && !b.anyC:
		return ""
	}
	return "no_protective_agreement"
}
func completeFocus48(b *batchState, f *Facts, doc []Unit, c *Coverage) {
	c.FirstModels, c.FirstRuns, c.FirstNerRuns = c.AIWindows, c.KoRuns, c.NERRuns
	c.Fallback = b.needsRest48(f, c)
	if c.Fallback == "" {
		return
	}
	if c.Fallback == "incomplete" {
		b.miss = true
		c.warn("구간 누락 또는 모델 오류 · 선택 실험 중단")
		return
	}
	// Rebuild the aggregate in source order. Reusing a block's counters
	// would silently retain the partial result. Only exact leaf memos survive.
	want := c.Windows
	next := batchState{allDualO: true, bestO: 1, blocks: map[[32]byte]saved{}, memo: b.memo, replay: true}
	c.Windows, c.AIWindows, c.NERWindows, c.Cached = 0, 0, 0, 0
	for _, u := range doc {
		next.run(u.text, c)
	}
	if c.Windows != want || c.AIWindows != want || c.NERWindows != want || next.covered != c.Text || next.miss {
		next.miss = true
		c.warn("재검사 범위 불일치 · 공개 보류")
	}
	*b = next
}
