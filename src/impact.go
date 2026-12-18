package main

import (
	"flag"
	"fmt"
	"strings"
	"time"
)

var trial bool
var recheckDays int
var matrix struct {
	Categories                                                           [][5]string
	PublicEvent, PublicInfo, PublicChannel, Embargo, Control, Legal, Tag string
}

func add44(dst map[string][]string) {
	load("impact.json", &matrix)
	for _, v := range matrix.Categories {
		for j, k := range []string{"when", "what", "value"} {
			dst["#"+v[0]+k] = strings.Fields(v[j+2])
		}
	}
	for k, v := range map[string]string{"#done": matrix.PublicEvent, "#info": matrix.PublicInfo, "#channel": matrix.PublicChannel, "#stop": matrix.Embargo, "#identity": matrix.Control, "#law": matrix.Legal, "#criteria": matrix.Tag} {
		dst[k] = strings.Fields(v)
	}
}
func flags44() {
	flag.BoolVar(&trial, "archive-trial", false, "show shadow archive result only, cannot authorize disclosure")
	flag.IntVar(&recheckDays, "recheck-days", 0, "optional C-zone follow-up deadline in days, 0 disables time-bounded deferral")
}

type Impact struct {
	Domain   string `json:"domain"`
	Role     string `json:"risk"`
	Line     int    `json:"line"`
	Position string `json:"unit"`
	Basis    string `json:"basis"`
}
type evidence44 struct {
	Items                                                                        []Impact
	publicPair, publicTriple, disallow, credible, critical, reference, sensitive bool
}

func (z *evidence44) scan(m Matches, skip bool, place string, line int) {
	if len(m) == 0 {
		return
	}
	if m.has("#stop") {
		z.disallow = true
	}
	if m.has("#law") {
		z.critical = true
	}
	if m.has("#criteria") {
		z.reference = true
	}
	if m.has("#identity") {
		z.sensitive = true
	}
	// Never join entity roles across an unrelated sentence or between attachments.
	if skip {
		return
	}
	if m.has("#done") && !m.has("#stop", "future") {
		target := "#info"
		if !m.has(target) {
			target = "benign"
		}
		if m.has(target) && len(bind(m, []string{"#done", target}, nil)) == 2 {
			z.publicPair = true
			if m.has("#channel") && len(bind(m, []string{"#done", target, "#channel"}, nil)) == 3 {
				z.publicTriple = true
			}
		}
	}
	for _, row := range matrix.Categories {
		id := "#" + row[0]
		if !m.has(id+"what") || !m.has(id+"value") {
			continue
		}
		hits := bind(m, []string{id + "what", id + "value"}, nil)
		if len(hits) != 2 {
			continue
		}
		scoped := m.has(id+"when") && len(bind(m, []string{id + "what", id + "value", id + "when"}, nil)) == 3
		strength := "대상과 세부 항목 일치 · 시점 미확인"
		if scoped {
			z.credible = true
			strength = "대상·세부 항목·제한 시점 연결"
		}
		k := -1
		for i, x := range z.Items {
			if x.Domain == row[0] {
				k = i
				break
			}
		}
		p := Impact{row[0], row[1], line, strings.TrimSpace(place), strength}
		if k < 0 {
			z.Items = append(z.Items, p)
		} else if scoped {
			z.Items[k] = p
		}
	}
}

// No private text is added to the policy record.
func apply44(d *Decision, f *Facts, b *batchState, c *Coverage, complete, hazard bool) {
	z := f.impact
	d.Impact = z.Items
	d.deferPossible = complete && !cHasDamage(f, b) && !f.conflict && !f.seen["STAMP"] && !f.flags.objection && !f.flags.attached && !d.highConcern && !z.critical
	if len(z.Items) > 0 {
		d.contextType = "possible_impact"
		d.Explanation = append(d.Explanation, "거래·의사결정의 영향 가능성 확인 · 실제 피해는 미확인")
	}
	if z.critical {
		d.highConcern = true
	}
	veto := len(z.Items) > 0 || z.critical || z.reference || z.sensitive || z.disallow || f.flags.attached
	if veto {
		d.safeProof = false
		if d.Candidate == "O" {
			d.nominate("REVIEW")
			d.settle("REVIEW")
			d.HoldReason = "context_unknown"
		}
	}
	if z.critical && d.Disposition == "S" {
		d.settle("REVIEW")
		d.HoldReason = "possible_C"
	}
	if !complete || hazard || aiMode != "full" || f.flags.rel.caution {
		return
	}
	if len(z.Items) > 0 && d.Disposition == "REVIEW" && d.Candidate != "C" && !d.highConcern && !f.public && !f.flags.publication && !z.publicPair && !z.reference && !f.flags.objection && !f.flags.attached {
		if z.credible {
			d.nominate("S")
			d.HoldReason = "S_signal"
			if !b.unknown && (b.anyS || f.S || f.flags.sProof || b.hit) {
				d.settle("S")
				d.HoldReason = ""
				d.Explanation = append(d.Explanation, "업무 단계와 민감 항목에 추가 보호 근거가 일치 · 반출 승인 별도")
			}
		}
	}
	if veto || d.Disposition != "REVIEW" || d.Candidate == "C" || d.Candidate == "S" || !d.safeProof || f.uncertain || f.flags.sCue || f.flags.rel.valueCue || d.highConcern || d.contextType != "" {
		return
	}
	if z.publicTriple || z.publicPair && b.bestO >= .90 {
		if d.Candidate == "REVIEW" {
			d.nominate("O")
			d.HoldReason = "public_source"
			d.Explanation = append(d.Explanation, "공개 완료 표현과 안내·통계 대상 일치 · 승인 여부 미확인")
		}
	}
	if d.Candidate != "O" {
		return
	}
	d.OpenEvidence = "public_hint"
	if z.publicTriple {
		d.OpenEvidence = "channel_event_subject"
	} else if z.publicPair || f.flags.publication || f.public {
		d.OpenEvidence = "event_subject"
	}
	d.trialOK = d.OpenEvidence != "public_hint" && b.bestO >= .9 && c.OCR == 0 && c.Units == 1 && c.Windows == 1 && (c.Format == "text" || c.Format == "jsonl")
}
func cHasDamage(f *Facts, a *batchState) bool { return f.flags.dirty || a.weak || a.miss || a.unknown }

func bounded(d *Decision, c Coverage, h *Handling) {
	if h.Action != "review" || !d.deferPossible || zone != "C" || usage != "archive" || uncertainContext != "restrict" || recheckDays < 1 || recheckDays > 30 {
		return
	}
	if d.HoldReason != "conflict_or_damage" || !c.ModelComplete || !c.RulesComplete || !c.SourceComplete || c.OCR != 0 || c.Text == 0 || (c.Format != "text" && c.Format != "jsonl") {
		return
	}
	if !d.softStop {
		return
	}
	h.Floor = "C"
	h.Human = false
	h.Action = "protect_until_request"
	h.Trigger = "first_use_or_recheck_deadline"
}
func finishHandling(d *Decision, c Coverage) {
	applyHandling(d, c)
	a := d.Handling
	bounded(d, c, a)
	if a.Action == "protect_until_request" && recheckDays > 0 {
		a.Deadline = time.Now().UTC().Add(time.Hour * 24 * time.Duration(recheckDays)).Format(time.RFC3339)
	}
}
func probe44(d *Decision, raw []byte, c Coverage, doc []Unit) {
	if !trial || !d.trialOK || d.Candidate != "O" || d.Disposition != "REVIEW" || usage != "archive" || !d.safeProof || d.HoldReason != "public_source" || d.highConcern || mode == "off" || !c.SourceComplete || !c.ModelComplete || !c.RulesComplete || len(doc) != 1 || strings.ContainsAny(string(raw), "\f\x00") {
		return
	}
	// The extra NER pass is for the experiment only and never alters the effective grade.
	if !c.NERComplete {
		if sess == 0 {
			initNer()
		}
		found, weak := private(doc[0].text)
		if found || weak {
			return
		}
	}
	d.TrialGrade = "O"
}
func validate44() error {
	if recheckDays < 0 || recheckDays > 30 {
		return fmt.Errorf("recheck-days must be between 0 and 30")
	}
	return nil
}
