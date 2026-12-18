package main

import (
	"flag"
	"fmt"
)

// Grade and handling are independent. The host must enforce isolation and deny outbound transfers.
var uncertainContext, zone, minFloor string

func contextFlags() {
	flag.StringVar(&uncertainContext, "context", "ask", "ask or restrict (archive deferral only, never authorizes transfer)")
	flag.StringVar(&zone, "zone", "unknown", "administratively attested storage zone C, S, O or unknown")
	flag.StringVar(&minFloor, "archive-default", "S", "minimum unresolved protection C or S")
}
func contextOK() bool {
	return (uncertainContext == "ask" || uncertainContext == "restrict") && (zone == "C" || zone == "S" || zone == "O" || zone == "unknown") && (minFloor == "C" || minFloor == "S")
}

type Handling struct {
	Deadline string `json:"review_by,omitempty"`
	Evidence string `json:"approval_evidence"`
	Action   string `json:"action"`
	Floor    string `json:"minimum_protection"`
	Reason   string `json:"reason"`
	Human    bool   `json:"review_now"`
	Trigger  string `json:"recheck,omitempty"`
	Context  string `json:"context,omitempty"`
}

func applyHandling(d *Decision, c Coverage) {
	verified := d.Approval && d.Disposition == "O"
	h := &Handling{Evidence: "unknown", Action: "retain_grade", Floor: d.Disposition, Reason: "classified"}
	d.Handling = h
	if verified {
		h.Evidence = "signed_approval_and_publication"
	}
	h.Context = d.contextType
	if d.Disposition == "REVIEW" {
		if d.HoldReason == "" {
			d.HoldReason = "incomplete"
		}
		h.Floor = minFloor
		if d.Candidate == "C" || d.highConcern || d.HoldReason == "possible_C" || d.HoldReason == "incomplete" || d.Candidate == "REVIEW" || d.HoldReason == "opaque_review" || d.HoldReason == "conflict_or_damage" || d.HoldReason == "S_signal" {
			h.Floor = "C"
		}
		h.Human = true
		h.Action = "review"
		h.Reason = d.HoldReason
	}
	// Keep the observation distinct from a grade. A suspected identity,
	// location and threat trigger an independent minimum protection level.
	if d.Disposition != "C" && d.Parts.PotentialHarm() {
		h.Floor = "C"
		h.Human = true
		h.Reason = "person_location_danger_unresolved"
		h.Action = "review"
		d.deferPossible = false
		d.Explanation = append(d.Explanation, "보호 대상·위치 또는 신원·위해 단서 동시 발견 · 서로 연결되는지 확인할 때까지 C 구역에서 검토")
		if usage == "export" {
			h.Action = "hold_transfer"
		}
		if usage == "archive" && zone != "unknown" && zone != "C" {
			h.Action = "isolate"
		}
		return
	}
	// The grade describes content. A pending relationship affects custody only.
	if d.Disposition == "S" && d.unboundProtection {
		h.Floor = "C"
		h.Reason = "unresolved_protection"
		if usage == "archive" && zone == "C" {
			h.Action = "review"
			h.Human = true
			if recheckDays >= 1 && recheckDays <= 30 && uncertainContext == "restrict" {
				h.Action = "protect_until_request"
				h.Human = false
				h.Trigger = "transfer_or_downgrade_or_policy_change_or_expiry"
			}
		}
	}
	// A less protected or unverified destination is never silently treated as secure.
	if usage == "export" {
		h.Action = "hold_transfer"
		if !verified {
			h.Reason = "approval_unverified"
		} else {
			h.Reason = "destination_check_required"
		}
		return
	}
	if zone != "unknown" && rank(h.Floor) > rank(zone) {
		h.Action = "isolate"
		h.Reason = "insufficient_zone"
		h.Human = true
		return
	}
	if d.Disposition != "REVIEW" || uncertainContext != "restrict" {
		return
	}
	if !c.SourceComplete || !c.ModelComplete || !c.RulesComplete || c.Text == 0 || zone == "unknown" || c.OCR > 0 || c.Format != "text" && c.Format != "jsonl" {
		return
	}
	switch d.HoldReason {
	case "protective_scope", "agency_scope", "mixed_scope", "incomplete", "conflict_or_damage", "attachment_scope", "possible_C", "press_contact":
		return
	}
	// Scope of this experiment: no authority to move files or grant access.
	h.Action = "protect_until_request"
	h.Human = false
	h.Trigger = "transfer_or_downgrade_or_policy_change_or_expiry"
}

// Synonyms are indexed by the existing matcher. Labels are never taken from a case identifier.
var relations43 = map[string]string{
	"$legal":        "재판부 판결문 재판장 법원 판사 법률상 법령상 근거법 법조문",
	"$ban":          "공개금지 제공금지 배포금지 외부누설 누설금지 열람금지 비밀유지 비밀준수 비밀로유지 외부공개제한 금지명령",
	"$force":        "명령 결정문 의무 효력 유효 준수 발령 법적구속력 구속력 소송중 유지중",
	"$victim":       "증인 제보자 피해자 신고자 참고인 구조요청자 보호중인 신변보호 경호대상 목격자 가정폭력",
	"$location":     "피신 은신 도피 대피소 거처 동선 이동경로 생활시설 체류장소 거주지 숙박시설",
	"$harm":         "생명 보복 살해 위해 협박 폭행 습격 신체 안전위협 추적당 위험에처",
	"$investigate":  "수사 내사 압수수색 검찰 영장 형사사건 범죄 혐의자 공범 검거",
	"$tactic":       "동시집행 증거 물증 집행예정 압수수색지 장부 잠복 수사계획 수사기법 검거계획 수사망 피의자",
	"$impede":       "인멸 빼돌 은닉 도피 도주 도망 달아나 파기 증거가사라 수사방해 수사에지장 수사에차질",
	"$defence":      "군사 안보 국방 방위 외교 국가시설 국가중요 국가간 국익 적국",
	"$asset":        "경계 작전배치 암호 취약점 방호 방어망 양보선 양보한계 작전계획 비밀협정 좌표 취약구간 암호표 교섭안",
	"$loss":         "위협 지장 중대 심각 침해 위해 적대 누설 손상 무력화 국익손실",
	"$named":        "개인별 개별 실명 성명 이름 신청인 회원별 인별 사번 환자명 가구별 계좌주 예금주 본명 회원명 직원별",
	"$privateValue": "연체 상환 진료 투약 병력 질병명 급여액 신용점수 소득세 부채 계좌번호 환급계좌 휴대전화 집주소 자택주소 금융거래",
	"$closed":       "미공표 공표전 발표전 비공개 공고전 검토중 심의중 논의중 협상중 협상전 선정전 의결전 입찰전 미확정 결정전 미발표 외부공개전",
	"$market":       "부동산 택지 토지 필지 개발구역 예정부지 산업단지 상장주식 매수대상 국유지 용도지역 사업부지",
	"$event":        "매입 매각 보상 지정예정 입지선정 개발계획 취득 거래계획 매수 가격산정 수용계획 구역지정",
	"$inside":       "매입한도 협상한도 하한액 하한선 협상최저 최저수용 최저가격 원가내역 가격협상 미공개단가 최저단가 예정가격 심사평가표 평가점수 심사점수 채점표",
	"$completed":    "게시하였다 배포하였다 공개되었습니다 게재되었 공지했다 게재했다 공개되어 공개완료 배포완료 이미발표 열람가능 내려받을수 공표하였 공지하였 공개했습니다 공개되어있",
	"$medium":       "관보 누리집 시보 공보 공개포털 홈페이지 보도자료 공식사이트 공공데이터포털 공개게시판",
	"$artifact":     "운영시간 이용시간 운행시간표 접수기간 모집요강 요금표 사용설명서 통계표 연간통계 관람시간 휴무일 이용수칙 이용안내 신청요령 이용방법 연보 관람료",
	"$exceptions":   "비공개해제 해당없음 해제된 해제됐다 철회되 공개해도 예시문 위험이없 부인했다 루머 가상사례 가정한 무효화 일반론 미포함 소개자료 교육과정",
}

type relationEvidence struct{ legal, life, crime, security, person, deal, market, published, caution, context, valueCue, audience bool }

func (r *relationEvidence) collect(m Matches, skip bool) {
	r.valueCue = r.valueCue || m.has("privateData", "$name", "$priv", "$stage", "$closed", "$secretBusiness", "secretValue", "future", "$inside", "$privateValue", "$named")
	r.audience = r.audience || m.has("identity") && m.has("benign") && m.has("published")
	if m.has("$exceptions") {
		r.caution = true
		return
	}
	if skip {
		return
	}
	pair := func(keys ...string) bool {
		for _, k := range keys {
			if len(m[k]) == 0 {
				return false
			}
		}
		return len(bind(m, keys, nil)) > 0
	}
	if m.has("$legal") && m.has("$ban") {
		r.legal = r.legal || pair("$legal", "$ban", "$force")
	}
	if m.has("$victim") {
		r.life = r.life || pair("$victim", "$location", "$harm") || pair("$victim", "whereabouts", "$harm")
	}
	if m.has("$investigate") {
		r.crime = r.crime || pair("$investigate", "$tactic", "$impede")
	}
	if m.has("$defence") {
		r.security = r.security || pair("$defence", "$asset", "$loss")
	}
	if m.has("$named") {
		r.person = r.person || pair("$named", "$privateValue")
	}
	if m.has("$closed") {
		r.deal = r.deal || pair("$closed", "$inside")
	}
	if m.has("$market") {
		r.context = r.context || pair("$market", "$event")
		r.market = r.market || pair("$market", "$event", "$closed")
	}
	if m.has("$completed") {
		r.published = r.published || pair("$completed", "$artifact") || pair("$completed", "$medium", "benign")
	}
}
func (r relationEvidence) critical() bool { return r.legal || r.life || r.crime || r.security }

func extend(d *Decision, f *Facts, a *batchState, c *Coverage, complete, hazard bool) {
	r := f.flags.rel
	q := f.flags
	d.highConcern = q.cCue || a.anyC || r.critical()
	if r.context || f.seen["LAND"] {
		d.contextType = "potential_market_impact"
	}
	if r.deal || f.seen["DRAFT"] || f.seen["TRADE"] {
		d.contextType = "pending_internal_decision"
	}
	if d.contextType != "" {
		d.Explanation = append(d.Explanation, "정책상 사전 보호 대상 · 공개 권한과 실제 외부 영향은 별도 확인")
	}
	if d.contextType != "" || d.highConcern || r.caution {
		d.safeProof = false
		if d.Candidate == "O" {
			d.nominate("REVIEW")
			d.settle("REVIEW")
			d.HoldReason = "context_unknown"
		}
	}
	if d.highConcern && d.Disposition == "S" {
		d.settle("REVIEW")
		d.HoldReason = "possible_C"
	}
	if d.Disposition == "S" && a.anyS && !a.dualS && a.bestS < .60 && f.risk && f.seen["PERSON"] && !f.seen["PII"] && !q.sProof && !r.person {
		d.settle("REVIEW")
		d.HoldReason = "S_signal"
	}
	if !complete || hazard || r.caution || aiMode != "full" || d.Disposition != "REVIEW" {
		return
	}
	// Strong independent textual relations can support a protected grade. No outbound permission.
	if !f.public && !q.publication && !q.objection && !a.unknown {
		if d.Candidate == "C" && d.HoldReason == "C_signal" && a.dualC && f.uncertain && f.risk && !a.anyS && !a.anyO {
			d.settle("C")
			d.HoldReason = ""
			d.Explanation = append(d.Explanation, "보호 위험 단서와 두 문맥 점수가 C에 일치 · 반출 승인 별도")
			return
		}
		if d.Candidate == "S" && !d.highConcern && !a.anyC && d.HoldReason == "opaque_review" && f.S && (f.seen["LAND"] || f.seen["DRAFT"] || f.seen["TRADE"]) {
			d.settle("S")
			d.HoldReason = ""
			d.Explanation = append(d.Explanation, "거래·심의의 보호 근거 일치 · 실제 피해 발생 여부는 미확인")
			return
		}
	}
	// Apply explicit positive evidence to protected classes. A generic cue alone cannot establish O.
	if r.critical() && !f.public && !q.publication {
		name := "국가 중요 대상·보호 정보·영향"
		if r.legal {
			name = "명령 주체·금지 대상·효력"
		} else if r.life {
			name = "보호 대상·위치·위해"
		} else if r.crime {
			name = "수사·대상·방해 위험"
		}
		d.nominate("C")
		d.settle("C")
		d.HoldReason = ""
		d.Explanation = append(d.Explanation, fmt.Sprintf("%s가 같은 문맥에서 연결됨", name))
		return
	}
	if !d.highConcern && !f.public && !q.publication && d.Candidate != "C" && (r.deal || r.market || r.person) && !q.objection {
		name := "당사자와 민감 항목"
		if r.deal {
			name = "미확정 단계와 내부 평가·가격"
		} else if r.market {
			name = "미공표 상태와 거래 대상·계획"
		}
		d.nominate("S")
		d.Explanation = append(d.Explanation, name+" 연결")
		if !a.unknown && (r.deal || r.market || a.anyS || a.hit || f.seen["PII"]) {
			d.settle("S")
			d.HoldReason = ""
		} else {
			d.HoldReason = "S_signal"
		}
		return
	}
	// An audience term is not an actual field. This creates only a verification request.
	if d.Candidate == "REVIEW" && f.public && r.audience && q.sCue && !r.valueCue && !d.highConcern && d.safeProof && !f.uncertain && a.bestO >= .90 {
		d.nominate("O")
		d.HoldReason = "public_source"
		d.Explanation = append(d.Explanation, "공개 안내의 독자 범주만 감지 · 공개 승인 및 개인정보 재확인 필요")
	}
	if d.Candidate == "REVIEW" && (r.published || q.publication) && !q.sCue && !d.highConcern && d.safeProof && !f.uncertain && a.bestO >= .90 {
		d.nominate("O")
		d.HoldReason = "public_source"
		d.Explanation = append(d.Explanation, "공개 행위와 자료 유형 일치 · 승인 원문 대조 필요")
	}
}
