package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"time"
)

var pressMode = "review"
var reviewTo = "owner"
var logPath string
var openCases = map[[32]byte]string{}
var firstDeadline = map[[32]byte]string{}

type Review struct {
	ID      string `json:"id"`
	Reason  string `json:"reason"`
	Ask     string `json:"question"`
	To      string `json:"assigned_role"`
	Pause   bool   `json:"pause_transfer"`
	Repeat  bool   `json:"same_batch_repeat"`
	Protect string `json:"provisional_floor"`
}

func reviewFlags() {
	flag.StringVar(&pressMode, "press-contact", "review", "review, protect, or verified")
	flag.StringVar(&reviewTo, "review-to", "owner", "owner, officer")
	flag.StringVar(&logPath, "review-log", "", "optional metadata-only JSONL file")
}

var pressRx = regexp.MustCompile("보도자료|언론배포|보도시점|언론담당|배포즉시|보도참고")
var jobRx = regexp.MustCompile("담당자|담당부서|공보담당|보도문의|실무자|주무관|사무관|책임자|과장|공무원|부서장|주관부서")
var officeSpaced = regexp.MustCompile(`0[2-6][0-9]?[ )-][0-9]{3,4}[- ][0-9]{4}`)
var officeRx = regexp.MustCompile("대표번호|대표전화|부서전화|사무실전화|사무실번호|유선전화|내선번호|직통번호|담당전화|연락처|0[2-6][0-9]{7,9}")
var publicRx = regexp.MustCompile("공개안내|공개한|누리집|발표한|이미공개|게시한|보도자료|대외배포|공개용|배포한|공개문서|안내문|공개자료|공지사항|공개안|공개공고|공개된")
var scoresRx = regexp.MustCompile("점수|채점|평점|평가등급|감점|평가점|[0-9]점")
var evalRx = regexp.MustCompile("평가표|심사표|채점표|검토표|평가위원|면접|평가결과|응시자|참가자|응모자|지원자|수험번호|개인별|대상자별|사람별")
var attachmentRx = regexp.MustCompile("별첨|붙임|첨부|부록|추가자료|합본|뒷장|별지|동봉")

type contextGuard struct{ press, job, phone, pub, score, person, attached bool }

func (g *contextGuard) read(t string) {
	if !g.press {
		g.press = pressRx.MatchString(t)
	}
	if !g.job {
		g.job = jobRx.MatchString(t)
	}
	if !g.phone {
		g.phone = officeRx.MatchString(t)
	}
	if !g.pub {
		g.pub = publicRx.MatchString(t)
	}
	if !g.score {
		g.score = scoresRx.MatchString(t)
	}
	if !g.person {
		g.person = evalRx.MatchString(t)
	}
	if !g.attached {
		g.attached = attachmentRx.MatchString(t)
	}
}
func (g contextGuard) apply(d *Decision, c *Coverage, canVerify bool) {
	switch {
	case g.pub && g.person && g.score && (g.attached || c.Units > 1):
		d.HoldReason = "attachment_scope"
	case g.press && g.job && g.phone:
		if pressMode == "verified" && canVerify && usage == "archive" {
			return
		}
		if pressMode == "protect" && d.Candidate != "C" {
			d.nominate("S")
		}
		d.HoldReason = "press_contact"
	default:
		return
	}
	d.settle("REVIEW")
	if d.Candidate == "O" {
		d.nominate("REVIEW")
	}
}

var questions = map[string]string{
	"protective_scope":     "추가 보호 근거가 해당 공개 사본에 포함되는지 원문과 승인 범위를 확인해 주세요.",
	"mixed_scope":          "같은 자료에 보호 근거와 공개 근거가 있습니다. 각 구간의 승인 범위를 확인해 주세요.",
	"publication_scope":    "이 문장에서 언급한 자료도 해당 경로에 실제로 게시되었는지 확인해 주세요.",
	"context_unknown":      "공개 권한이나 외부 영향이 확정되지 않았습니다. 승인 범위와 시점을 확인하세요.",
	"possible_C":           "상위 보호 등급에 해당하는 사유가 있습니까?",
	"attachment_scope":     "공개 안내문에 개인별 평가 점수가 함께 있습니다. 첨부표까지 공개가 승인됐습니까?",
	"press_contact":        "보도자료의 실명과 연락처가 공개 승인본에 포함된 업무용 연락처입니까?",
	"S_signal":             "업무상 보호할 실제 정보인지, 예시나 빈 서식인지 확인해 주세요.",
	"C_signal":             "높은 보호 등급의 근거와 적용 기간을 확인해 주세요.",
	"conflict_or_damage":   "예외·가림·문자 손상 등으로 확정하지 못했습니다. 원본과 대조해 주세요.",
	"incomplete":           "원본 전체의 판독을 확인하지 못했습니다. 온전한 원본으로 다시 검사해 주세요.",
	"public_source":        "공개 근거가 있으나 승인 원본을 확인하지 못했습니다. 승인된 판본을 확인해 주세요.",
	"publication_conflict": "공개 표시와 보호 신호가 충돌합니다. 공개 범위와 효력을 확인해 주세요.",
	"evidence":             "등급 확정 근거가 부족합니다. 문서의 보호 근거 또는 공개 범위를 확인해 주세요.",
	"opaque_review":        "상위 등급 가능성 또는 모델 간 불일치가 있습니다. 원문과 대조해 주세요.",
}

func attachReview(d *Decision, raw []byte, c Coverage) {
	if d.Disposition != "REVIEW" || (usage == "export" && d.Enforcement.Decision == "DENY" && !d.Enforcement.Human) {
		return
	}
	if d.HoldReason == "" {
		d.HoldReason = "incomplete"
	}
	if d.Handling == nil {
		applyHandling(d, c)
	}
	to := reviewTo
	if to == "" {
		to = "owner"
	}
	if d.Coverage.Exclusion != nil || d.LimitType == "administrative" || d.Handling.Action == "isolate" || d.HoldReason == "attachment_scope" || d.HoldReason == "possible_C" || d.HoldReason == "mixed_scope" || usage == "export" {
		to = "officer"
	}
	floor := "S"
	if d.Candidate == "C" || d.HoldReason == "possible_C" || d.HoldReason == "incomplete" {
		floor = "C"
	}
	if d.Handling != nil {
		floor = d.Handling.Floor
	}
	key := sha256.New()
	key.Write(encode([]string{policyID, scopeID, pack.ID, usage, zone, minFloor, uncertainContext, agency, mode, aiMode, d.HoldReason, pressMode, to, c.Format, d.Candidate}))
	key.Write(raw)
	digest := [32]byte(key.Sum(nil))
	id, repeat := openCases[digest]
	if !repeat || c.Text == 0 {
		var nonce [16]byte
		_, err := rand.Read(nonce[:])
		check(err)
		id = hex.EncodeToString(nonce[:])
		repeat = false
		if c.Text > 0 && len(openCases) < 8192 {
			openCases[digest] = id
		}
	}
	// Preserve the earliest follow-up date within this process. Persistent scheduling belongs to the host.
	if d.Handling.Deadline != "" {
		if until, ok := firstDeadline[digest]; ok {
			d.Handling.Deadline = until
			if t, err := time.Parse(time.RFC3339, until); err != nil || !time.Now().Before(t) {
				d.Handling.Human = true
				d.Handling.Action = "review"
				d.Handling.Trigger = "deadline_reached"
			}
		} else if _, tracked := openCases[digest]; tracked {
			firstDeadline[digest] = d.Handling.Deadline
		}
	}
	ask := questions[d.HoldReason]
	if ask == "" {
		ask = questions["evidence"]
	}
	if d.Handling.Action == "protect_until_request" {
		ask = "반출·하향 신청, 정책 변경 또는 보류 기한 도달 시 확인 · " + ask
	}
	if d.Handling.Action == "isolate" {
		ask = "현재 영역의 보호 수준을 초과합니다. 보호 영역을 먼저 확보하세요. " + ask
	}
	d.Review = &Review{id, d.HoldReason, ask, to, true, repeat, floor}
}
func emit(out *json.Encoder, d Decision) error {
	if gradeOnly {
		return out.Encode(makeReport68(d))
	}
	d.identify()
	if d.Enforcement.Decision == "" {
		d.applyPolicy()
	}
	if d.Disposition == "REVIEW" && d.Review == nil {
		attachReview(&d, nil, d.Coverage)
	}
	if logPath != "" && d.Review != nil {
		f, e := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
		if e != nil {
			return fmt.Errorf("검토 기록 열기 실패")
		}
		v := d.Review
		e = json.NewEncoder(f).Encode(map[string]any{"time": time.Now().UTC().Format(time.RFC3339Nano), "id": v.ID, "reason": v.Reason, "to": v.To, "repeat": v.Repeat, "use": usage, "floor": v.Protect, "policy": policyID, "scope_id": scopeID, "constraint": d.LimitType, "exclusion": d.Coverage.Exclusion, "action": d.Handling.Action, "review_by": d.Handling.Deadline, "review_now": d.Handling.Human, "evidence": d.Handling.Evidence, "release": false})
		err := f.Close()
		if e != nil || err != nil {
			return fmt.Errorf("검토 기록 저장 실패")
		}
	}
	if d.Handling.Trigger == "deadline_reached" {
		d.applyPolicy()
	}
	d.Report = d.buildReport()
	if err := writeEvidenceLog(d); err != nil {
		return err
	}
	if brief {
		return printSummary(os.Stdout, d)
	}
	return out.Encode(d)
}
