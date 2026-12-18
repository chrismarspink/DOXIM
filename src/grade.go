package main

import "doxim.local/ecm/guard"

// The scanner manages recommendations and content decisions, never export rights.
// A prediction can be withdrawn. A prior C/S observation cannot be forgotten
// just because an intervening rule asked for review.
func (d *Decision) transition(candidate, disposition string, source []byte, coverage *Coverage) bool {
	prior := d.protectionPeak
	for _, s := range []string{d.Candidate, d.Disposition} {
		if (s == "C" || s == "S") && rank(s) > rank(prior) {
			prior = s
		}
	}
	if candidate != "C" && candidate != "S" && candidate != "REVIEW" && candidate != "O" {
		return false
	}
	if disposition != "REVIEW" && disposition != candidate {
		return false
	}
	if prior != "" && candidate != "REVIEW" && rank(candidate) < rank(prior) {
		return false
	}
	if candidate == "O" && d.openVeto {
		return false
	}
	if disposition == "O" {
		if coverage == nil || d.Candidate != "O" || d.Disposition != "REVIEW" ||
			d.HoldReason != "public_source" || !d.copyMatches(source, *coverage) {
			return false
		}
	} else if coverage != nil || source != nil {
		return false
	}
	if candidate == "C" || candidate == "S" {
		prior = candidate
	}
	d.protectionPeak = prior
	d.Candidate, d.Disposition, d.Approval = candidate, disposition, disposition == "O"
	return true
}

func (d *Decision) nominate(candidate string) {
	if candidate == d.Candidate {
		return
	}
	d.transition(candidate, "REVIEW", nil, nil)
}

func (d *Decision) settle(result string) {
	d.transition(d.Candidate, result, nil, nil)
}

// Block positive copy evidence on independent protective findings, including
// supplemental relations found after the lexical/model pass. The scanner and
// connector share the same scope check. No extra text/model pass is needed.
func (d *Decision) applyCopyFloor(c Coverage) {
	if d.Parts.CustodyPending() {
		d.unboundProtection = true
	}
	reason, why := "", ""
	switch {
	case !d.Parts.Consistent(c.Text, c.Units):
		reason, why = "incomplete", "추가 보호 검사의 판독 범위 미확인"
	case d.Parts.RestrictsOpen():
		reason, why = "protective_scope", "공개 후보와 문서 내 별도 보호 근거 또는 범위 불확실성이 함께 발견됨"
	default:
		return
	}
	d.openVeto = true
	d.safeProof = false
	d.trialOK = false
	d.deferPossible = false
	// A late C relation or hint conflicts with an S-only storage decision.
	// Keep the earlier suggestion visible as evidence, but require C storage
	// and a new review. Neither a hint nor a conflict by itself proves C.
	if reason == "incomplete" || d.Parts.Grade == "C" || d.Parts.HintGrade == "C" || d.Parts.HighRisk || d.Parts.Assertion != nil && (d.Parts.Assertion.Kind == guard.AtRiskLocation || d.Parts.Assertion.Kind == guard.ActiveOrder) {
		d.highConcern = true
		if d.Candidate == "S" || d.Disposition == "S" {
			d.settle("REVIEW")
			d.OpenEvidence = ""
			if reason == "incomplete" {
				d.HoldReason = reason
				d.Explanation = append(d.Explanation, why)
			} else {
				d.HoldReason = "possible_C"
				d.Explanation = append(d.Explanation, "S 추천과 상위 보호 단서가 충돌함 · C 보호 수준에서 근거 확인 필요")
			}
			return
		}
	}
	if d.Candidate != "O" && d.Disposition != "O" {
		return
	}
	d.nominate("REVIEW")
	d.OpenEvidence = ""
	d.HoldReason = reason
	d.Explanation = append(d.Explanation, why)
}

func (d *Decision) clearForCopy() bool {
	x := d.support
	return d.safeProof && !d.openVeto && !d.highConcern && d.contextType == "" && d.PublicationGap == nil &&
		d.protectionPeak == "" && !x.GuardC && !x.GuardS && !x.PII && !x.Conflict && !x.Weak &&
		!x.Unknown && !x.Multi && !x.Attachment && !x.Market && !x.Internal
}

// Called after the privacy and contact guard. The pre-guard result may
// affect the contact policy, but cannot by itself issue a content grade.
func (d *Decision) copyMatches(source []byte, c Coverage) bool {
	if baseDiagnostic || d.Candidate != "O" || d.Disposition != "REVIEW" || d.HoldReason != "public_source" ||
		!d.clearForCopy() || !c.SourceComplete || !c.RulesComplete || !c.ModelComplete || !c.NERComplete ||
		c.Text <= 0 || c.Text != c.Scanned || c.Exclusion != nil || c.rasterProblem() ||
		!d.Parts.Consistent(c.Text, c.Units) || d.Parts.RestrictsOpen() || len(source) == 0 || c.Bytes != len(source) || !eligibleApproved(source, c) || d.fingerprint != digestSource(source) {
		return false
	}
	return true
}
func (d *Decision) confirmCopy(source []byte, c Coverage) {
	if d.transition("O", "O", source, &c) {
		d.HoldReason = ""
		d.Explanation = append(d.Explanation, "승인본과 공개본 양쪽 서명 및 SHA-256 일치 · 등급만 확인")
	}
}
