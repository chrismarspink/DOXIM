package main

import "strings"

// Changes record the applied state, never a hypothetical audit vote.
type GradeStep struct{ Stage, Candidate, Disposition, Hold string }

func (d *Decision) checkpoint(stage string) {
	t := d.Trace
	if t == nil {
		return
	}
	if n := len(t.Changes); n > 0 {
		last := t.Changes[n-1]
		if last.Candidate == d.Candidate && last.Disposition == d.Disposition && last.Hold == d.HoldReason {
			return
		}
	}
	t.Changes = append(t.Changes, GradeStep{stage, d.Candidate, d.Disposition, d.HoldReason})
}

type TraceState struct {
	Changes                                           []GradeStep `json:"changes,omitempty"`
	BaseRules, CommonHints, MeaningTopics, AgencyRows int
	Entry, Resolved, Reason                           string
	Marks                                             []string
	MinO, BestS, BestC                                float64
}

func traceEvidence(f *Facts, a *batchState, c *Coverage, resolved, prior, reason string) *TraceState {
	t := &TraceState{BaseRules: len(rules), CommonHints: len(common), MeaningTopics: len(meaning.Topics), AgencyRows: len(local), Entry: prior, Resolved: resolved, Reason: reason, MinO: a.bestO, BestC: a.bestC, BestS: a.bestS}
	add := func(x bool, s string) {
		if x {
			t.Marks = append(t.Marks, s)
		}
	}
	q := f.flags
	add(f.public, "explicitPublic")
	add(q.publication, "pairPublic")
	add(f.uncertain, "uncertain")
	add(f.risk, "risk")
	add(f.block, "block")
	add(f.conflict, "conflict")
	add(q.dirty, "dirty")
	add(q.revoked, "revoked")
	add(a.weak, "weak")
	add(f.seen["STAMP"], "stamp")
	add(f.seen["MASK"], "mask")
	add(a.unknown, "unknown")
	add(a.strongest == "REVIEW", "modelStop")
	add(a.hit, "hit")
	add(q.cProof, "cProof")
	add(q.sProof, "sProof")
	add(q.cCue, "cCue")
	add(q.sCue, "sCue")
	add(q.objection, "objection")
	add(a.anyC, "anyC")
	add(a.anyS, "anyS")
	add(a.anyO, "anyO")
	add(a.allDualO, "dualO")
	add(a.dualC, "dualC")
	add(a.dualS, "dualS")
	add(f.C, "factC")
	add(f.S, "factS")
	add(c.NERComplete, "nerComplete")
	for _, m := range a.memo {
		for _, s := range m.pause {
			add(true, "model_"+s)
		}
	}
	for id := range f.seen {
		if !strings.HasPrefix(id, "local:") {
			add(true, "r_"+id)
		}
	}
	return t
}
