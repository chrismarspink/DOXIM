package guard

import (
	"regexp"
	"strings"
)

var commonRoles = map[string]string{
	"priceParty":       "응찰자 응찰업체 입찰자 입찰사 입찰업체 투찰자 투찰업체 발주자 낙찰자 가격절충 협상업체 상대업체 구매협상 매입협상 사업제안 조달협상 계약상대방 인수협상 거래상대방 협상상대 입찰참가자 경쟁입찰 수의계약",
	"priceDetail":      "제시액 제안금액 제시금액 예정가액 수용금액 수용가능액 계약한도 매입상한 최저제안 견적금액 가격제안서 제안가격 상한가액 입찰가격 입찰금액 할인한도 한도금액 구매한도 조정단가 지불한도",
	"pricePhase":       "개봉전 협의용 개찰전 입찰전 심사전 내부용 내부 비밀 비공개 미공개 미개봉 확정전 선정전 미확정 승인전 마감전 공개전 협상중 협상용",
	"financeWho":       "예금주 채무자 대출자 수익자 거래자 차주 계약자별 고객별 개인별 조합원별 법인별 이용자별 계좌별 명의인별 가입자별",
	"financeVal":       "신용등급 신용점수 연체일수 잔액 채무액 원리금 대출금 미수금 채권액 부채 상환금 상환내역 이체내역 지급내역 거래내역 입출금 계좌잔고",
	"safetyWho":        "신고자 신고인 보호대상자 제보자 증인 고발자 피해자 피해아동 협조자 목격자 고발인",
	"safetyPlace":      "은신처 거주지 소재지 신변보호시설 피신처 보호시설 임시숙소 위치 숙소주소 자택 대피경로 출입경로 이동동선 동선 거처",
	"safetyHarm":       "보복 위해위험 살해 협박 신변위험 생명위협 상해 위해를 위협 폭행",
	"authority":        "해당법령 관련법령 법률에따라 법령에의해 법률상 타법령 다른법률 다른법령 소송법 특별법 비밀엄수의무 비밀유지의무",
	"obligation":       "비밀유지 비공개규정 공개금지 열람금지 누설금지 비공개로 공표금지 외부공개금지 제공금지 비밀로 비밀엄수",
	"classified":       "경계구역 작전통신 방위계획 군사시설 군사작전 보안시설 대테러 비상통신 방호계획 국가중요시설 군사보안",
	"classifiedDetail": "좌표 암호키 진입경로 경비배치 경비계획 취약점 기밀 통신망도 비밀키 경계배치 작전주파수",
	"exception45":      "연습용 교육용 예제용 예시문 단순예시 빈양식 기재예 견본 빈서식 해당없음 해당사항없 적용되지않 공개로전환 비공개해제 작성예시 작성방법 모의훈련",
	"regulated45":      "신용정보 금융거래 거래정보 대출내역 계좌내역 입출금내역 계좌거래 과세정보 과세자료 납세정보 의료기록 진료기록 병력 질병정보 환자정보 재산신고 재산등록 금융실명 납세자료 채무내역 비밀보호 고객정보",
	"formal45":         "법제 조제항 법시행령 법시행규칙 법령 법률 의무자 법에따라 법에의한",
	"catalog45":        "담당부서 담당업무 업무내용 업무수행 관한사항 관련사항 관한정보 관련정보 세부업무 세부내용 대상정보 세부기준 기준표 관리업무 비공개사유 소관업무",
}

// The scanner compiles the same words into its multi-pattern search.
// Return a copy to avoid mutable cross-module policy state.
func RoleVocabulary() map[string]string {
	m := make(map[string]string, len(commonRoles))
	for id, w := range commonRoles {
		m[id] = w
	}
	return m
}

const (
	SafetyLocation  = "ATTESTED_SAFETY_LOCATION"
	OperationPlan   = "ATTESTED_OPERATION_PLAN"
	PrivateLedger   = "ATTESTED_PRIVATE_LEDGER"
	ConfidentialBid = "ATTESTED_UNOPENED_BID"
)

func possessiveStems(group string) string {
	var stems []string
	for _, w := range strings.Fields(commonRoles[group]) {
		stems = append(stems, regexp.QuoteMeta(strings.TrimSuffix(w, "별")))
	}
	return "(" + strings.Join(stems, "|") + ")"
}
func alternativesFor(groups ...string) string {
	var words []string
	for _, g := range groups {
		s, ok := commonRoles[g]
		if !ok {
			panic("missing relation type")
		}
		for _, w := range strings.Fields(s) {
			words = append(words, regexp.QuoteMeta(w))
		}
	}
	return "(" + strings.Join(words, "|") + ")"
}

// A bounded noun phrase must contain a subject and its own attribute.
// A neighbouring subject or a keyword elsewhere cannot fill either role.
// A record in a list, instructions, a hypothetical or a denial is not
// sufficient proof. Caller still verifies document integrity and vetoes.
var (
	safety     = regexp.MustCompile("((신변|긴급|임시|신원|신고자)?보호(조치)?(중인|중|대상인|대상)?|피신(중인)?|신원비공개|가정폭력|범죄|학대)(의|를받는|을받는)?" + alternativesFor("safetyWho") + "(의|인|가|이|에게|에대한)?(현재|현|임시|실제|실|머무는|체류하는|피신한){0,2}" + alternativesFor("safetyPlace"))
	safetyRisk = regexp.MustCompile(alternativesFor("safetyWho") + "(의|가|이)?(현재|임시|실제|머무는|피신한)?" + alternativesFor("safetyPlace"))
	harm       = regexp.MustCompile(alternativesFor("safetyHarm"))
	operation  = regexp.MustCompile(alternativesFor("classified") + "(의|별|용|중|에대한)?(실제|구체적|비상|세부|상세|야간|현재)?" + alternativesFor("classifiedDetail"))
	finance    = regexp.MustCompile(possessiveStems("financeWho") + "(별|각각의|개인별|의|별로|별실제)(현재|월별|누적|대출|예금|계좌|미납|실제)?" + alternativesFor("financeVal"))
	tender     = regexp.MustCompile(alternativesFor("priceParty") + "(별|의|별로|가제시한|가낸|가제출한|별최종)(최종|실제|예정|개별)?" + alternativesFor("priceDetail"))
	unopened   = regexp.MustCompile(alternativesFor("pricePhase"))
	retained   = regexp.MustCompile("((수록|저장|입력|기록|표시|기재|명시|정리|포함|공유|첨부|관리|보관|제시|삽입|명기|등록)(했|하였|되었|됐|되어있|돼있|한|된|해둔|합니다|함|됨|중)|적혀있|적었|적은(자료|표|목록|내역)|적어둔|나와있|나온다|실려있|담겼|담겨있|담았다|그대로남|원문그대로)")
	nonAssert  = regexp.MustCompile("예시|연습|설명용|교재|익명|가명|빈서식|가린|가렸다|공란|질문|삭제|무관|지웠|하라고|안된다|작성법|작성요령|하지|않|없는|없다|이라면|였다면|다며|인지|가정한|만약|대신|아니다|거짓|잘못|철회|예정이다|계획이다|여부|기준표|유의사항|양식|모두제외|공개전환|전체공개|대상아님|누락|종료|해제|소멸|취소|만료|평균|합계|총계|통계|집계|인원수|분포|추이|[?？]")
)
var afterNoun = regexp.MustCompile("^([을를이가와과은는]|까지|도|만)?(도|를|가|을)?(그대로|상세히|함께|직접|따로|별도로|모두|빠짐없이|상세하게|표에|첨부에|대장에|부록에|문서에|개별적으로){0,2}$")

func recorded(s string, re *regexp.Regexp) bool {
	ix := re.FindStringIndex(s)
	if ix == nil {
		return false
	}
	suffix := s[ix[1]:]
	if len(suffix) > 0 {
		p := retained.FindStringIndex(suffix)
		if p != nil && p[0] <= 60 && afterNoun.MatchString(suffix[:p[0]]) {
			return true
		}
	}
	// An attributive verb immediately preceding the subject is also bound.
	first := s[:ix[0]]
	for _, end := range []string{"기록한", "명기된", "기재한", "수록된", "첨부한", "기재된", "수록한", "기록된", "적어둔"} {
		if strings.HasSuffix(first, end) {
			return true
		}
	}
	return false
}
func attested(s string) (string, string) {
	if len(s) < 18 || len(s) > 640 || !retained.MatchString(s) || nonAssert.MatchString(s) || Lesson28.MatchString(s) || Negative28.MatchString(s) || Removed28.MatchString(s) || OrderExpired28.MatchString(s) {
		return "", ""
	}
	switch {
	case recorded(s, safety) || recorded(s, safetyRisk) && harm.MatchString(s):
		return "C", SafetyLocation
	case recorded(s, operation):
		return "C", OperationPlan
	case recorded(s, tender) && unopened.MatchString(s):
		return "S", ConfidentialBid
	case recorded(s, finance):
		return "S", PrivateLedger
	}
	return "", ""
}
func AttestedRule(r string) bool {
	switch r {
	case IdentityHarm, SafetyLocation, OperationPlan, PrivateLedger, ConfidentialBid:
		return true
	}
	return false
}
