package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"strings"
	"time"
)

var usage = "archive"
var syncBytes = 32 << 10
var publicKey, register, publishedKey, publishedList string
var audit bool
var approved = map[[32]byte]int64{}
var extraConcepts = map[string]string{
	"$context":        "보도 언론 배포 담당 문의 과장 공무원 사무관 주무관 책임자 부서 실무자 전화 내선 대표 번호 연락처 누리집 발표 공개 게시 공지 점수 채점 평점 평가 심사 면접 응시자 참가자 지원자 개인별 사람별 응모자 검토표 수험번호 대상자별 별첨 붙임 첨부 부록 추가자료 합본 뒷장 별지 동봉",
	"$authority":      "법원 재판부 판사 사법부 재판장 가처분",
	"$bar":            "금지 열람제한 봉인 제공불가 열람불가 금한 금지한 제한명령 유출불가 비공개명령 비공개결정 공개제한",
	"$inforce":        "유효 효력 살아있 적용중 유지중 해제되지 해제전 여전히 현재도 연장되",
	"$incident":       "보호중인 피해자 증인 제보자 신고자 보복 피해아동 신변 노출위험 협박",
	"$justice":        "증거인멸 압수수색 혐의자 피의자 수사중 수사대상 기소전 영장 검찰 수사팀 범죄수사",
	"$impair":         "은폐 삭제 인멸 폐기 없애 없앨 파기 조작 훼손 처분 도주 망실 손상 유실 빼돌",
	"$vital":          "국가기밀 국가안보 국가안전 군사기밀 국방 국가이익 외교교섭",
	"$secret":         "암호키 기밀자료 비밀문서 작전계획 경비계획 보안등급 국가기밀 비밀지정 방위계획",
	"$name":           "성명 실명 이름 사원별 가입자별 개인별 개인마다 사람별 명단 본인 명의",
	"$priv":           "계좌번호 질환 진단 병명 연체료 채무 잔액 의료비 내역 개인번호 전화번호 검진 소득액 사번 급여액 주민번호 환불계좌",
	"$stage":          "진행중 검토중 심의중 미확정 확정전 발표전 사전협의 공표전 공고전 의결전 내부검토 결정전 협상중 협의중 비공개",
	"$secretBusiness": "채점 심사점수 개별점수 개별의견 평가표 평가점수 가격하한 단가 원가율 영업비밀 설계도 산출내역",
	"$tainted":        "손상 판독불가 인식실패 누락되 미복원 미검사 읽지못 □ 복호화실패",
	"$expiry":         "취소 철회 해제 만료 지났 폐기결정 종료됨 무효 효력이없 효력을잃 소멸되 가정하면 인용문 예시문",
	"$disagree":       "가려지지않 가리지않 미처리 그대로남 남아 있는채로 일부만 지우지않 삭제하지않",
	"$published":      "배포된 게시된 공표한 공지한 고시된 발표된 공개한 공개된 공시한 게재된 배포한 공유한 게시한 공개완료 공표완료",
	"$safeForm":       "합계 총계 요약통계 연간통계 안내문 요금표 운영시간 이용시간 이용안내 접수방법 시간표 빈서식 표준양식 이용방법",
}

type signals struct {
	rel relationEvidence
	contextGuard
	cCue, cProof, sProof, sCue, dirty, revoked, publication, objection bool
}

func (q *signals) collect(m Matches, s string) {
	if len(m) == 0 {
		return
	}
	if m.has("$context") {
		q.contextGuard.read(s)
	}
	q.dirty = q.dirty || m.has("$tainted")
	q.revoked = q.revoked || m.has("$expiry")
	q.objection = q.objection || m.has("$disagree")
	q.cCue = q.cCue || m.has("$incident", "$justice", "$vital", "$secret") || m.has("$authority") && m.has("$bar") || m.has("criminal") && m.has("evidence", "hinder")
	q.sCue = q.sCue || m.has("identity", "$name", "$priv", "privateData", "$secretBusiness", "$stage", "secretValue")
	if m.has("$published") && m.has("$safeForm", "benign") && !m.has("future") && !strings.Contains(s, "비공개") && !strings.Contains(s, "미공개") {
		q.publication = true
	}
	if m.has("absence") && !m.has("remains", "$disagree") || exempt.MatchString(s) || m.has("$expiry") {
		return
	}
	// Evidence must belong to one local span. The document-wide flags can veto, never create, a relation.
	matches := func(names ...string) bool { return len(bind(m, names, nil)) > 0 }
	if !q.cProof {
		q.cProof = matches("$authority", "$bar", "$inforce") || matches("$justice", "evidence", "$impair") || matches("criminal", "evidence", "$impair") || matches("$incident", "whereabouts", "threat") || matches("$vital", "$secret", "nationalHarm")
	}
	if !q.sProof {
		q.sProof = matches("$name", "$priv") || matches("$stage", "$secretBusiness")
	}
}

func policyFlags() {
	flag.StringVar(&usage, "use", "archive", "archive or export (classification only, never sends)")
	flag.IntVar(&syncBytes, "sync-bytes", 32<<10, "advisory synchronous plain text byte budget")
	flag.StringVar(&publicKey, "approval-key", "", "path to a trusted pinned hex Ed25519 public key")
	flag.StringVar(&register, "approvals", "", "path to a signed local manifest")
	flag.StringVar(&publishedKey, "published-key", "", "independent trusted key for published hashes")
	flag.StringVar(&publishedList, "published", "", "signed local publication manifest")
	flag.BoolVar(&audit, "audit", false, "include experimental counters, never used as authorization")
}

const policyID = "Docxim-p2.67-lab"

type Approval struct {
	Policy    string `json:"policy"`
	Use       string `json:"use"`
	SHA       string `json:"sha256"`
	Expires   int64  `json:"expires"`
	Signature string `json:"signature"`
}

func signed(a Approval) []byte { return encode([]any{a.Policy, a.Use, a.SHA, a.Expires}) }
func initPolicy() error {
	if pressMode != "review" && pressMode != "verified" && pressMode != "protect" || reviewTo != "owner" && reviewTo != "officer" {
		return errors.New("invalid review mode")
	}
	if usage != "archive" && usage != "export" || syncBytes < 0 || syncBytes > maxText {
		return errors.New("invalid use or sync-bytes")
	}
	approved = map[[32]byte]int64{}
	if publicKey == "" && register == "" && publishedKey == "" && publishedList == "" {
		return nil
	}
	// Separate approval and publication records. No one source grants an O.
	// Records are purpose-specific. A grade record is not an outbound grant.
	known, k, err := readManifest(publicKey, register, policyID)
	if err != nil {
		return err
	}
	if publishedKey == "" && publishedList == "" {
		return nil
	}
	releases, k2, err := readManifest(publishedKey, publishedList, policyID+"/published")
	if err != nil {
		return err
	}
	if string(k) == string(k2) {
		return errors.New("two distinct trusted keys required")
	}
	for id, until := range known {
		if released, seen := releases[id]; seen {
			approved[id] = min(until, released)
		}
	}
	return nil
}
func readManifest(publicKey, register, expected string) (map[[32]byte]int64, []byte, error) {
	err := errors.New("invalid registry, signature or trust key")
	key, e := os.ReadFile(publicKey)
	if e != nil {
		return nil, nil, err
	}
	pub, e := hex.DecodeString(strings.TrimSpace(string(key)))
	if e != nil || len(pub) != ed25519.PublicKeySize {
		return nil, nil, err
	}
	st, e := os.Stat(register)
	if e != nil || st.Size() > 32<<20 {
		return nil, nil, err
	}
	raw, e := os.ReadFile(register)
	if e != nil {
		return nil, nil, err
	}
	var list []Approval
	if json.Unmarshal(raw, &list) != nil || len(list) == 0 {
		return nil, nil, err
	}
	tmp := map[[32]byte]int64{}
	for _, a := range list {
		sig, e := hex.DecodeString(a.Signature)
		if e != nil || !ed25519.Verify(pub, signed(a), sig) || a.Policy != expected || a.Use != usage {
			return nil, nil, err
		}
		data, e := hex.DecodeString(a.SHA)
		if e != nil || len(data) != 32 {
			return nil, nil, err
		}
		id := [32]byte(data)
		if _, dup := tmp[id]; dup {
			return nil, nil, err
		}
		tmp[id] = a.Expires
	}
	return tmp, pub, nil
}
func eligibleApproved(raw []byte, c Coverage) bool {
	return c.NERComplete && registeredBytes(raw, c)
}
func registeredBytes(raw []byte, c Coverage) bool {
	if len(approved) == 0 || c.OCR != 0 || c.Format != "text" && c.Format != "jsonl" {
		return false
	}
	until, ok := approved[sha256.Sum256(raw)]
	return ok && until > time.Now().Unix()
}
func queueHint(c Coverage) string {
	if c.Format != "text" && c.Format != "jsonl" || c.Bytes > syncBytes || c.OCR > 0 || c.Text > syncBytes {
		return "async"
	}
	return "sync"
}

type Diagnostics struct {
	Baseline, Before, Raw, TestArchive, TestLoose, TestForced                                            string
	StrongC, StrongS, Public, Hold, Uncertain, Conflict, Unknown, Dirty, CCue, SCue, DualC, DualS, DualO bool
}

func resolve(d Decision, f *Facts, a *batchState, c *Coverage) Decision {
	q := f.flags
	prior, was := d.Candidate, d.Disposition
	// A named entity can veto public use. It cannot prove a document's S grade by itself.
	solidC, solidS := f.C || q.cProof, f.S || q.sProof
	hazardous := f.conflict || q.revoked || a.weak || f.seen["STAMP"] || f.seen["MASK"] || q.dirty
	complete := c.SourceComplete && c.RulesComplete && c.ModelComplete && !a.miss && (mode != "all" || c.NERComplete)
	blocked := hazardous || !complete
	// Missing, partial, or conflicting evidence never creates O. New semantic links are protective only.
	if q.cProof && d.Candidate != "C" {
		d.nominate("C")
		d.Explanation = append(d.Explanation, "보호 대상·제한·위험이 같은 범위에서 일치")
	}
	if q.sProof && d.Candidate != "C" && d.Candidate != "S" {
		d.nominate("S")
		d.Explanation = append(d.Explanation, "개인별 값 또는 결정 전의 평가·거래 근거 일치")
	}
	if d.Candidate == "O" && (blocked || q.cCue || q.objection || a.anyS || a.anyC || f.risk || f.block || a.unknown || !a.anyO || !a.allDualO || a.bestO < .90 || q.sCue) {
		d.nominate("REVIEW")
		d.Explanation = append(d.Explanation, "공개 근거와 독립적인 확인 조건 불일치")
	}
	d.settle("REVIEW")
	reason := "evidence"
	switch {
	case !complete:
		reason = "incomplete"
	case hazardous:
		reason = "conflict_or_damage"
	case d.Candidate == "C":
		if solidC || (a.dualC && q.cCue && !a.unknown && !f.public) {
			d.settle("C")
		} else {
			reason = "C_signal"
		}
	case d.Candidate == "S":
		if q.cCue || a.anyC {
			reason = "possible_C"
		} else if solidS && (a.anyS || f.seen["PII"] || f.seen["PASSPORT"] || q.sProof && !a.anyO || !f.public && !q.publication && !q.objection) || (a.dualS && q.sCue && !a.unknown && !f.public && !q.publication) {
			d.settle("S")
		} else {
			reason = "S_signal"
		}
	case d.Candidate == "O":
		reason = "public_source"
	case f.public || q.publication:
		reason = "publication_conflict"
	}
	d.guard = q.contextGuard
	if audit {
		d.Trace = traceEvidence(f, a, c, d.Candidate, prior, reason)
	}
	d.safeProof = complete && !hazardous && !q.cCue && !q.objection && !a.anyC && !a.anyS && !f.risk && !f.block && !a.unknown && !solidC && !solidS && !a.hit && a.anyO && a.allDualO
	if d.Disposition == "S" && (!solidS && f.uncertain || f.uncertain && a.anyO && f.block || a.anyC) {
		d.settle("REVIEW")
		reason = "opaque_review"
	}
	if d.Disposition == "C" && f.uncertain && a.anyO && f.block {
		d.settle("REVIEW")
		reason = "opaque_review"
	}
	// Transport restrictions are reported separately, never used to erase a supported grade.
	if d.Disposition == "REVIEW" {
		d.HoldReason = reason
	}
	d.checkpoint("resolution")
	extend(&d, f, a, c, complete, hazardous)
	d.checkpoint("extension")
	d.softStop = q.revoked || f.seen["MASK"]
	apply44(&d, f, a, c, complete, hazardous)
	d.checkpoint("context")
	scope45(&d, f, a, c, complete, hazardous)
	d.checkpoint("scope")
	refine(&d, f, a, c, complete, hazardous)
	d.checkpoint("refinement")
	if usage == "export" {
		d.checkSignals(f, a, solidC, solidS)
		d.checkpoint("signals")
	}
	if audit {
		// Separate counterfactuals. No changes to candidate, disposition, or release.
		narrow := d.Disposition
		if complete && !hazardous && narrow == "REVIEW" {
			switch d.Candidate {
			case "C":
				if a.anyC && a.bestC >= .80 {
					narrow = "C"
				}
			case "S":
				if !q.cCue && (solidS || a.bestS >= .80) {
					narrow = "S"
				}
			default:
				if (f.public || q.publication) && a.anyO && !q.cCue && !q.sCue && !f.block && !f.risk && !q.objection && a.allDualO {
					narrow = "O"
				}
			}
		}
		loose := narrow
		if complete && loose == "REVIEW" {
			if solidC || a.anyC {
				loose = "C"
			} else if solidS || a.anyS {
				loose = "S"
			} else if a.anyO || f.public || q.publication {
				loose = "O"
			}
		}
		forced := loose
		if complete && forced == "REVIEW" && a.rawVote != "" {
			forced = a.rawVote
		}
		d.Signal = &Diagnostics{prior, was, a.rawVote, narrow, loose, forced, solidC, solidS, f.public || q.publication, f.block, f.uncertain, f.conflict, a.unknown, q.dirty, q.cCue, q.sCue, a.dualC, a.dualS, a.allDualO}
	}
	return d
}
