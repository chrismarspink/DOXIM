package main

import "strings"

// Only the requested operation is evaluated. An archive decision can never
// authorize an export. The engine has no authority to send files.
type Enforcement struct {
	Operation  string   `json:"operation"`
	Decision   string   `json:"decision"`
	Code       string   `json:"reason_code"`
	Detail     string   `json:"reason"`
	Next       string   `json:"next_step"`
	Inspection string   `json:"inspection"`
	Human      bool     `json:"review_now"`
	Appeal     bool     `json:"review_on_request"`
	Zone       string   `json:"zone,omitempty"`
	Conditions []string `json:"transfer_flags,omitempty"`
}

// A risk cue can support a protected grade. Report it to the PEP without
// converting an already supported grade back to REVIEW.
func (d *Decision) checkSignals(f *Facts, a *batchState, solidC, solidS bool) {
	add := func(when bool, code string) {
		if when {
			d.transferFlags = append(d.transferFlags, code)
		}
	}
	add(d.Disposition == "C" && !a.dualC || d.Disposition == "S" && !a.dualS, "MODEL_CORROBORATION_MISSING")
	add(d.Disposition == "C" && !solidC || d.Disposition == "S" && !solidS, "RULE_CORROBORATION_MISSING")
	add(f.uncertain, "RISK_OR_PENDING_CUE")
	add(f.block, "RESTRICTION_OR_TIMING")
	add(a.unknown, "UNKNOWN_TOKEN")
	add(f.flags.objection, "COUNTER_EVIDENCE")
}

func (d *Decision) policyDecision() Enforcement {
	h, c := d.Handling, d.Coverage
	p := Enforcement{Operation: usage, Inspection: "SCANNED", Zone: zone}
	if usage == "export" {
		p.Conditions = d.transferFlags
		p.Zone = ""
	}
	result := func(action, code, msg, next string, human, appeal bool) Enforcement {
		p.Decision, p.Code, p.Detail, p.Next, p.Human, p.Appeal = action, code, msg, next, human, appeal
		return p
	}
	if c.Exclusion != nil || !c.SourceComplete || !c.RulesComplete || !c.ModelComplete || c.Text <= 0 || c.Text != c.Scanned || c.rasterProblem() || (mode == "all" && !c.NERComplete) {
		p.Inspection = "INCOMPLETE"
		code := "INSPECTION_INCOMPLETE"
		if c.Exclusion != nil {
			p.Inspection = "OUT_OF_SCOPE"
			code = "OUT_OF_SCOPE"
		}
		if c.Exclusion == nil && c.rasterProblem() {
			return result("DENY", "OCR_"+strings.ToUpper(c.OCRStatus), "이미지 전체 판독 확인 불가", "판독 상태를 확인한 뒤 원본을 대조하거나 다시 검사", usage == "archive", usage == "export")
		}
		if usage == "archive" {
			return result("DENY", code, "일반 보관 불가 · 판독 범위 또는 완료 여부 미확인", "격리 후 지원 형식과 원본 상태 확인", true, false)
		}
		return result("DENY", code, "판독 범위 또는 완료 여부 미확인", "온전한 원본으로 재검사하거나 별도 심사 요청", false, true)
	}
	if c.OCR > 0 && (d.Disposition == "O" || d.Candidate == "O") {
		return result("REVIEW", "OCR_SOURCE_CHECK", "이미지 판독 완료 · 공개 범위 미확인", "공개 근거와 실제 이미지 원본 대조", true, false)
	}
	if h == nil || (usage != "archive" && usage != "export") {
		return result("DENY", "INVALID_CONTEXT", "정책 적용 조건이 불완전함", "관리자에게 정책 확인 요청", true, false)
	}
	if usage == "archive" {
		switch {
		case (h.Floor != "C" && h.Floor != "S" && h.Floor != "O") || h.Floor == "O" && !d.Approval:
			return result("REVIEW", "VERIFY_FLOOR", "보호 수준 미확정", "기관의 보호 기준 확인", true, false)
		case h.Action == "isolate" || rank(h.Floor) > rank(zone) && zone != "unknown":
			return result("DENY", "INSUFFICIENT_ZONE", "보관 영역의 보호 수준 부족", "지정한 보호 영역으로 격리", true, false)
		case zone == "unknown" || (zone != "C" && zone != "S" && zone != "O"):
			return result("REVIEW", "VERIFY_ZONE", "보관 영역의 보호 수준 미확인", "저장소의 보호 수준 확인", true, false)
		case h.Human:
			return result("REVIEW", "VERIFY_GRADE", "보호 등급 또는 적용 범위 충돌", "검토 질문에 따라 근거 확인", true, false)
		case h.Action == "protect_until_request" && (h.Floor == "C" || h.Floor == "S"):
			return result("ALLOW", "PROTECTED_STORAGE", "지정한 보호 수준에서 임시 보관 가능", "전송·하향·정책 변경 또는 기한 도달 시 재검토", false, false)
		case h.Action == "retain_grade" && (d.Disposition == "C" || d.Disposition == "S" || d.Disposition == "O" && d.Approval):
			return result("ALLOW", "ZONE_MATCH", "보관 영역의 보호 조건 충족", "해당 등급을 유지하고 전송 시 별도 검사", false, false)
		}
		return result("REVIEW", "VERIFY_GRADE", "보호 수준 미확정", "보호 기준 확인", true, false)
	}
	// No local grade, including O, is a valid grant. An outstanding decision
	// can only be resolved by a trusted ECM on a new, scoped request.
	if d.Disposition == "C" || d.Disposition == "S" {
		next := "예외가 필요하면 담당자에게 근거를 제출하고 승인된 사본으로 재검사"
		if d.support.PII {
			next = "보호 항목을 확인해 필요한 부분을 가리고 최종 사본 재검사"
		}
		return result("DENY", "PROTECTED_"+d.Disposition, d.Disposition+" 등급 원본의 일반 반출 제한", next, false, true)
	}
	if d.Disposition == "O" || (d.Candidate == "O" && d.HoldReason == "public_source") {
		if !c.NERComplete {
			return result("DENY", "PRIVACY_RESCAN", "전 구간 개인정보 검사 미완료", "최종 사본 전체를 -ner all로 재검사", false, true)
		}
		if d.Approval && d.Disposition == "O" {
			return result("DENY", "TRANSFER_SCOPE_REQUIRED", "공개 판본 확인 · 이 요청의 전송 권한 미확인", "ECM에서 사용자·목적·수신처·경로 및 유효한 반출 권한 확인", false, true)
		}
		return result("DENY", "APPROVAL_REQUIRED", "이 사본에 유효한 반출 승인 미확인", "ECM에서 동일 판본의 공개 근거와 수신처·목적별 승인 확인 후 다시 요청", false, true)
	}
	if d.HoldReason == "C_signal" && d.Candidate == "C" && !d.support.Public && !d.support.Conflict && !d.support.Attachment && !d.support.Multi && !d.support.Weak {
		return result("DENY", "PROTECT_PENDING_C", "상위 보호 단서가 있어 일반 반출 제한 · C 확정 전", "예외 또는 등급 정정이 필요하면 담당자에게 검토 요청", false, true)
	}
	ask := questions[d.HoldReason]
	if ask == "" {
		ask = questions["evidence"]
	}
	return result("REVIEW", "EVIDENCE_REVIEW", "근거가 부족하거나 적용 조건이 충돌함 · 반출 보류", ask, true, false)
}
func (d *Decision) applyPolicy() {
	if d.Handling == nil {
		finishHandling(d, d.Coverage)
	}
	p := d.policyDecision()
	d.Enforcement = p
	h := d.Handling
	h.Human = p.Human
	if usage == "export" {
		h.Action = "hold_transfer"
		h.Reason = p.Code
		if !p.Human && p.Appeal {
			h.Trigger = "on_new_request"
		}
	} else if p.Decision == "DENY" {
		h.Action = "isolate"
		h.Reason = p.Code
		if p.Inspection != "SCANNED" || p.Code == "OCR_SOURCE_CHECK" {
			h.Floor = "C"
		}
	} else if p.Decision == "REVIEW" && h.Action == "retain_grade" {
		h.Action = "review"
		h.Reason = p.Code
	}
}
