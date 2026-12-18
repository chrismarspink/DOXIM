package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// No confidence percentage is inferred from softmax scores, rule counts or lack of hits.
type Finding struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}
type EvidenceReport struct {
	Observations []string    `json:"review_observations,omitempty"`
	Enforcement  Enforcement `json:"enforcement"`
	Engine       string      `json:"engine"`
	Policy       string      `json:"policy"`
	Profile      string      `json:"scope_id"`
	Agency       string      `json:"agency,omitempty"`
	Use          string      `json:"use"`
	Hash         string      `json:"source_sha256,omitempty"`
	Grade        string      `json:"suggested_grade"`
	Decision     string      `json:"engine_result"`
	Basis        []Finding   `json:"basis"`
	Gaps         []Finding   `json:"gaps"`
	Check        []Finding   `json:"outbound_checks"`
	Probability  *float64    `json:"calibrated_probability"`
	Reliability  string      `json:"reliability"`
	Action       string      `json:"storage_or_transfer_action"`
	Floor        string      `json:"minimum_protection"`
	Recheck      bool        `json:"recheck_before_transfer"`
	Release      bool        `json:"release"`
}
type supportSignals struct {
	Observations                                                                                       []string
	Rules                                                                                              []string
	PII, Public, GuardC, GuardS, Unknown, Weak, Conflict, Contact, Attachment, Market, Internal, Multi bool
}

func (d *Decision) collectSupport(f *Facts, a *batchState) {
	d.unboundProtection = f.uncertain
	x := &d.support
	// Observations describe the evidence, never authorize an action or change the grade.
	note := func(ok bool, code string) {
		if ok {
			x.Observations = append(x.Observations, code)
		}
	}
	note(f.scope.uncoveredSections(), "UNBOUND_SECTION")
	note(f.publication.personal, "PERSONAL_FIELD_OR_AUDIENCE")
	note(f.publication.veto, "PUBLICATION_RESTRICTION")
	note(f.flags.cCue && !f.flags.cProof, "C_CUE_WITHOUT_PROOF")
	note(f.flags.sCue && !f.flags.sProof, "S_CUE_WITHOUT_PROOF")
	note(f.conflict || f.flags.objection || f.flags.revoked, "CONFLICT_OR_WITHDRAWAL")
	note(a.weak || a.unknown, "TOKEN_OR_ENTITY_UNCERTAIN")
	note(a.anyC && a.anyS || a.anyO && (a.anyC || a.anyS), "WINDOW_DISAGREEMENT")
	note(a.strongest == "REVIEW", "MODEL_ABSTAINED")
	note(!f.public && !f.flags.publication && !f.impact.publicPair && !f.flags.rel.published && len(f.scope.notices) == 0 && f.publication.kind == "", "NO_BOUND_PUBLICATION")
	for k := range f.seen {
		if strings.HasSuffix(k, ":UNBOUND") {
			note(true, "RELATION_NOT_ATTRIBUTED")
			break
		}
	}
	for id := range f.seen {
		x.Rules = append(x.Rules, id)
	}
	sort.Strings(x.Rules)
	x.PII = a.hit
	x.Unknown = a.unknown
	x.Weak = a.weak
	x.Public = f.public || f.flags.publication || f.impact.publicPair || f.flags.rel.published
	x.GuardC = f.C || f.flags.cProof
	x.GuardS = f.S || f.flags.sProof
	x.Conflict = f.conflict || f.flags.objection || f.flags.revoked
	x.Contact = f.flags.press && f.flags.phone
	x.Attachment = f.flags.attached && f.flags.score
	x.Market = f.flags.rel.context || f.seen["LAND"] || f.flags.rel.market
	x.Internal = f.flags.rel.deal || f.seen["DRAFT"] || f.seen["TRADE"]
	x.Multi = a.anyC && a.anyS || a.anyO && (a.anyS || a.anyC)
}
func (d *Decision) buildReport() *EvidenceReport {
	c, x := d.Coverage, d.support
	e := &EvidenceReport{Enforcement: d.Enforcement, Engine: version, Policy: policyID, Profile: scopeID, Agency: agency, Use: usage, Hash: d.fingerprint, Grade: d.Candidate, Decision: d.Disposition, Recheck: true, Reliability: "uncalibrated", Gaps: []Finding{}}
	if d.Disposition == "REVIEW" && d.HoldReason != "public_source" {
		e.Observations = x.Observations
	}
	if d.Handling != nil {
		e.Action = d.Handling.Action
		e.Floor = d.Handling.Floor
	}
	if e.Grade == "REVIEW" || e.Grade == "" {
		e.Grade = "UNDETERMINED"
	}
	add := func(k, n string) { e.Basis = append(e.Basis, Finding{k, n}) }
	gap := func(k, n string) { e.Gaps = append(e.Gaps, Finding{k, n}) }
	verify := func(k, n string) { e.Check = append(e.Check, Finding{k, n}) }
	if d.Parts != nil && d.Parts.Custody.Denied > 0 {
		add("CUSTODY_DENIAL_CLAIM", "금지 조치가 없거나 해제되었다는 문구 확인 · 별도 권한 증거 필요")
	}
	if d.Parts.CustodyPending() {
		add("CUSTODY_LIMIT_UNVERIFIED", "규범 근거와 공개·유통 제한 단서가 있음 · 같은 대상인지, 현재 유효한지 확인 필요")
	}
	if d.Disposition == "S" && d.unboundProtection {
		add("S_PENDING_CONTEXT", "위험 단서의 적용 범위 미확인 · 등급 S 유지, 최소 보호 C")
	}
	for _, id := range x.Rules {
		msg := map[string]string{"PII": "식별번호 또는 전화번호 형식", "MASK": "가림 표시", "PASSPORT": "여권 항목과 번호 형식", "STAMP": "보안 등급 표기", "EMAIL": "이메일 형식", "hold": "공개 시점 또는 제한 표시"}[id]
		for _, r := range rules {
			if id == r.id {
				msg = r.title + " · " + r.level + " 기준"
			}
		}
		if msg == "" {
			msg = "추가 기준 일치 · 적용 범위 확인"
		}
		add(id, msg)
	}
	if x.GuardC {
		add("C_ground", "상위 보호 규칙 또는 관계 근거가 있음")
	}
	if x.GuardS {
		add("S_ground", "민감 정보 보호 규칙 또는 관계 근거가 있음")
	}
	if x.PII {
		add("entity", "개인 식별 정보와 관련 속성의 연결을 감지")
	}
	if d.publicBasis != "" {
		add("public_relation", d.publicBasis)
	}
	if x.Public {
		add("public_cue", "공개 관련 표현 확인 · 실제 승인과 별개")
	}
	if x.Market || d.contextType == "potential_market_impact" {
		gap("market", "공식 공표 시점과 선행 거래에 미칠 영향을 문서만으로 확인할 수 없음")
		verify("market", "공고 원문이 이 대상과 가격까지 포함하는지 확인")
	}
	if x.Internal || d.contextType == "pending_internal_decision" {
		gap("decision", "검토·거래 정보의 결정 상태와 적용 시점 확인 필요")
		verify("decision", "최종 의결 또는 공표 증빙과 첨부 범위를 대조")
	}
	if len(d.Impact) > 0 {
		add("impact", "사회적 영향 관련 조건 발견 · impact 항목 참조")
		if !x.Market && !x.Internal {
			gap("impact", "실제 영향과 예외 조건은 별도 근거 필요")
		}
	}
	if x.Conflict {
		gap("conflict", "보호 단서와 예외·철회 단서를 함께 확인")
	}
	if x.Contact {
		gap("contact", "보도자료 연락처의 공개 범위 미확인")
	}
	if x.Attachment {
		gap("appendix", "첨부 평가표의 승인 범위 확인 필요")
	}
	if d.Model != "" {
		add("context_model", "결합 모델의 추천 "+d.Model)
	}
	if d.Ko != nil {
		add("koelectra", "KoELECTRA 단독 신호 "+d.Ko.Grade+" · 결합 모델과 같은 추론을 사용")
	}
	if len(d.transferFlags) > 0 {
		verify("transfer_conditions", "반출 제한 사유는 enforcement.transfer_flags에서 확인")
	}
	if x.Multi {
		gap("windows", "서로 다른 구간의 모델 추천이 다름")
	}
	if d.Ko != nil && d.Ko.Grade != "REVIEW" && e.Grade != "UNDETERMINED" && d.Ko.Grade != e.Grade {
		gap("ko_disagreement", "KoELECTRA 추천과 최종 추천이 다름")
	}
	if d.Model != "" && d.Model != "REVIEW" && e.Grade != "UNDETERMINED" && d.Model != e.Grade {
		gap("model_disagreement", "문맥 모델과 규칙 적용 후의 추천이 다름")
	}
	if x.Unknown || x.Weak {
		gap("token_or_entity", "미등록 표현 또는 불확실한 개인정보 단서가 있음")
	}
	if d.Approval {
		add("signed", "원문 해시와 별도 승인·배포 서명 일치")
	}
	if e.Grade == "O" && !d.Approval {
		gap("no_approval", "이 판본에 대한 공개 승인을 확인하지 못함")
	}
	if e.Grade == "C" || e.Grade == "S" {
		verify("protected", "원본의 보호 사유가 남아 있는지 확인하고 전송 사본을 별도로 검사")
	}
	if c.Exclusion != nil {
		gap(c.Exclusion.Code, "사전 판정 범위 밖 · 분류 근거로 사용할 수 없음")
	} else if !c.SourceComplete || !c.ModelComplete || !c.RulesComplete || c.Text <= 0 || c.Scanned != c.Text {
		gap("coverage", "문서 전체 판독 또는 검사 완료를 확인하지 못함")
	}
	if c.rasterProblem() && c.Exclusion == nil {
		gap("raster", "이미지 판독 미완료 · "+ocrMessage(c.OCRStatus))
	} else if c.OCR > 0 && c.Exclusion == nil {
		add("raster_read", "OCR 검출 영역 처리 완료")
		verify("raster_source", "원본의 미검출 영역과 공개 범위는 전송 전 별도 확인")
	}
	if !c.NERComplete && c.Text > 0 {
		gap("privacy_scope", "별도 개인정보 모델이 모든 구간을 검사하지 않음")
		verify("privacy", "전송 사본 전체에 개인정보 검사를 수행")
	}
	if d.Review == nil && d.Disposition == "REVIEW" && d.HoldReason != "" && d.HoldReason != "public_source" && c.Exclusion == nil {
		if q := questions[d.HoldReason]; q != "" {
			gap(d.HoldReason, q)
		}
	}
	if d.Review != nil {
		verify(d.Review.Reason, d.Review.Ask)
		if d.HoldReason != "public_source" && c.Exclusion == nil && d.HoldReason != "incomplete" {
			n := questions[d.HoldReason]
			if n == "" {
				n = questions["evidence"]
			}
			gap(d.HoldReason, n)
		}
	}
	if d.HoldReason == "public_source" && e.Grade != "O" {
		gap("no_approval", "승인된 공개 원문을 확인하지 못함")
	}
	if len(e.Basis) == 0 {
		add("no_basis", "등급을 뒷받침할 근거가 충분하지 않음")
	}
	if usage == "archive" {
		verify("rescan", "실제 전송할 최종 사본을 전송용 기준으로 다시 검사")
	}
	verify("authorization", "ECM에서 동일 버전·수신처·목적·승인 권한·만료와 철회 여부를 확인")
	return e
}
func digestSource(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

var evidencePath string
var evidenceFile *os.File

func openEvidenceLog() error {
	if evidencePath == "" {
		return nil
	}
	if evidencePath == logPath {
		return fmt.Errorf("검토 로그와 근거 로그는 별도 파일 필요")
	}
	f, err := os.OpenFile(evidencePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("새 근거 로그를 만들 수 없음 · 기존 파일은 덮어쓰지 않습니다")
	}
	evidenceFile = f
	return nil
}
func writeEvidenceLog(d Decision) error {
	if evidenceFile == nil {
		return nil
	}
	return json.NewEncoder(evidenceFile).Encode(struct {
		Time     string          `json:"time"`
		Record   *EvidenceReport `json:"record"`
		Coverage Coverage        `json:"coverage"`
	}{time.Now().UTC().Format(time.RFC3339Nano), d.Report, d.Coverage})
}
