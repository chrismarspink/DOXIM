package guard

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed workflow_terms.json
var workflowTerms []byte

type workflowGroup struct {
	Topic                       string
	Offices, ConflictingOffices int
	Subjects, Fields            []string
}

var workGroups = func() []workflowGroup {
	var source struct {
		Hash    string
		Catalog []workflowGroup
	}
	if err := json.Unmarshal(workflowTerms, &source); err != nil || len(source.Hash) != 64 || len(source.Catalog) == 0 {
		panic("missing workflow catalogue")
	}
	for _, t := range source.Catalog {
		if t.Topic == "" || t.Offices < 4 || len(t.Subjects) == 0 || len(t.Fields) == 0 {
			panic("invalid workflow topic")
		}
	}
	return source.Catalog
}()

// Only evidence roles and one-based clause numbers leave the process.
// A certificate is not a publication/transfer authorization.
type WorkflowEvidence struct {
	Topic     string `json:"topic"`
	Record    int    `json:"record_clause"`
	Directive int    `json:"directive_clause"`
	Support   int    `json:"agency_support"`
	Competing int    `json:"agency_conflicts"`
	Binding   string `json:"binding"`
}

var (
	workUncertain = regexp.MustCompile("취소|철회|해제|중단|가정|사례|강의|강좌|교육용|훈련|모의|교재|실습|가상|예제|예시|양식|견본|샘플|템플릿|참고용|보도|언론|게시|홈페이지|배포|대외|누리집|공개|홍보|공고|안내문|수강|체험|불필요|종결|확정된|종료|마감|완료|회수|부인|생략|삭제|가림|가명처리|익명|허위|아니|없음|없다|없습니다|않|무관|별개|반면|한편|타기관|다른|붙임|첨부|별첨|부록|지침서|인용|설명회|정정|정책소개|별도안건")
	workCritical  = regexp.MustCompile("비밀|법률|법령|법정비공개|명령|대통령령|외교|군사|국방|안보|국가안전|보안|수사|재판|범죄|형사|구금|기소|경찰|검찰|피고|피의|신변|위협|위험|생명|신고자|제보자|증인|피해자|안전|테러|방호|보호대상|은신처|취약점|망구성|암호|배치도|평면도|비밀번호|법제[0-9]+조")
	workDirective = regexp.MustCompile("(검토|제출|회신|결재|심의|송부|협의|분석|조정|지급|작성|보고|수정|보완|반영|정리|심사|확인|점검|전달|검증).{0,20}(주십|주시|주세요|주길|바랍|바람|요청|부탁|할것)")
	workPending   = regexp.MustCompile("검토|심의|심사|협의|수립|진행중|작성중|결재전|결정전|확정전|잠정|미확정|조정안|변경안|개정안|초안|심의안|안건|수정안|내부|협상|계획안")
	workProduct   = regexp.MustCompile("자료|보고|조서|초안|의견|내역|문서|결과|산정|지급|명부|명단|계획|안건|수정안|검토안|변경안|조정안|개정안|항목별|부서별|사업별|개인별|세부|점수|계약|대상자|단가|실적|제안서|추진안|평정")
	workRef       = regexp.MustCompile("^(이와관련하여|이에따라|이에|위|해당|이|동|상기|앞서언급한)(자료|건|안건|안|보고서|내용|계획|사항|결과|의견|내역|검토안|사업)")
)

func hasRole(s string, roles []string) bool {
	for _, v := range roles {
		if strings.Contains(s, v) {
			return true
		}
	}
	return false
}
func hasPair(s string, g workflowGroup) bool {
	for _, a := range g.Subjects {
		i := strings.Index(s, a)
		if i < 0 {
			continue
		}
		for _, b := range g.Fields {
			if a == b {
				continue
			}
			if strings.Contains(s[:i], b) || strings.Contains(s[i+len(a):], b) {
				return true
			}
		}
	}
	return false
}
func workClauses(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune("\n\r.;。；", r) })
}

// No inference over an unrelated paragraph, quotation, or different file.
func BindWorkflow(text string) *WorkflowEvidence {
	if text == "" || len(text) > 16384 || !utf8.ValidString(text) || strings.ContainsAny(text, "?？!！|｜「」『』‘’“”\"'<>\f\t\u2028\u2029") {
		return nil
	}
	flat := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, text)
	if workUncertain.MatchString(flat) || workCritical.MatchString(flat) {
		return nil
	}
	parts := workClauses(text)
	for i, s := range parts {
		parts[i] = strings.Join(strings.Fields(s), "")
	}
	for i, s := range parts {
		if !workDirective.MatchString(s) || utf8.RuneCountInString(s) > 150 {
			continue
		}
		for j := i; j >= 0 && j >= i-1; j-- {
			r := parts[j]
			if i == j && workRef.MatchString(s) {
				continue
			}
			if !workProduct.MatchString(r) || utf8.RuneCountInString(r) > 150 || !workPending.MatchString(r) {
				continue
			}
			for _, g := range workGroups {
				if !hasPair(r, g) {
					continue
				}
				how := "IN_CLAUSE"
				if i != j {
					how = "REPEATED_SUBJECT"
					match := false
					for _, a := range g.Subjects {
						if strings.Contains(r, a) && strings.Contains(s, a) {
							match = true
							break
						}
					}
					if !match {
						if !workRef.MatchString(s) {
							continue
						}
						how = "DIRECT_REFERENCE"
					}
					for _, other := range workGroups {
						if other.Topic != g.Topic && hasRole(s, other.Subjects) && !hasRole(r, other.Subjects) && (!match || hasPair(s, other)) {
							how = ""
							break
						}
					}
					if how == "" {
						continue
					}
				}
				return &WorkflowEvidence{g.Topic, j + 1, i + 1, g.Offices, g.ConflictingOffices, how}
			}
		}
	}
	return nil
}
