package guard

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Evidence is a type and its location only. No patient, identifier,
// diagnosis, evaluation, price or other raw substance may leave this pass.
type RecordEvidence struct {
	Kind      string `json:"kind"`
	Clause    int    `json:"clause"`
	Attribute string `json:"attribute"`
	Stage     string `json:"stage"`
}

const (
	amountRole = "NEGOTIATION_BOUND"
	scoreRole  = "INDIVIDUAL_OUTCOME"
	healthRole = "PATIENT_CARE"
	// Cardinal values written in several scripts, never numbers without a unit.
	koreanNum    = "([영공일이삼사오육칠팔구십백천만억조]{1,18}|(열|스물|서른|마흔|쉰|예순|일흔|여든|아흔)(한|두|세|네|다섯|여섯|일곱|여덟|아홉)?|하나|둘|셋|넷|다섯|여섯|일곱|여덟|아홉)"
	writtenValue = "([0-9]{1,16}(억|만|천|백|십|조)?([0-9]{1,4}(만|천|백|십)?)?|" + koreanNum + ")"
	individualID = "([a-z]{0,4}[0-9]{1,12}|[가나다라마바사아자차카타파하일이삼사오육칠팔구십]번|[가-힣]{2,4}씨?)"
)

var (
	contraryRecord = regexp.MustCompile("교육용|양식|서식|견본|교재|예시|예제|실습|가상|모의|연습|대역|허구|가명|익명|무관|공란|빈칸|가려|가림|삭제|마스킹|대체한|치환|정정|정정문|취소|철회|해제|무효|추측|가정한|한다면|했다면|만약|추정|사실무근|사실이아|사실과다|거짓|사실이없|잘못|오류|아니|아닙|아니다|해당없|관계없|관련없|적지않|기재하지않|하지않았|받지않|되지않았|치료중이아|치료중이지않|허구의|만들어낸|인용문|사례연구|작성방법|작성요령|작성예|샘플|언급하지|선택지|제외한|위조|의심사례|오해|규정상|가이드라인|소문|거짓말|허위|비유|농담|소설|대본|초과여부|선택문항")
	contraryClause = regexp.MustCompile("통계|가이드|평균|합격선|기준점|커트라인|합계|집계|분포|총계|총액|발생률|유병률|추이|계약이끝|낙찰결과|최종낙찰|이미공개|발표했|공개했|공개한|공개됐다|공개하였|게시했|공시했|예년|작년|작년도|예시|상담방법|포함하지|필요없|가정할|질문|물었|사실을부인|소문|다른업체|다른사람|다른계약|여부|지원자수|응시자수|누구나|전혀|지급기준|수준이라면|설명자료")
	liveDeal       = regexp.MustCompile("(협상|교섭|입찰|조건협의|조건을협의|가격협의)(이|은|는|가|을|를)?(현재|지금|아직)?(진행|계속|하는|진행하는|하고있는)?중|낙찰전|개찰전|계약체결전|협상이끝나지않")
	fixedPrice     = regexp.MustCompile("(매입예정가격|예정가격|입찰예정가|양보한도|최저매도가격|최저매각가|최저수용액|협상한도|가격상한|가격하한|협상최저선|하한금액|최소수용액|최고제시액|최소제시액|최종제시가|최대지불액|한계가격)(을|를|은|는|이|가|:)?" + writtenValue + "원(으로|이다|입니다|이었|으로서|에)(정했|정하였|결정|산정|설정|계산|확정|책정|정해|한정|제시|기록|고정|합의|유지|하였|했|잡았|삼았|$)")
	beforeResults  = regexp.MustCompile("미공개|미공표|공표전|발표전|공개전|미발표|발표하지않은|공개하지않은|공표되지않은|발표되지않은|공개되지않은")
	hiring         = regexp.MustCompile("채용|면접|심사|승진|인사평가|서류전형|선발|전형결과|평가결과")
	scoreClaim     = regexp.MustCompile("(지원자|응시자|지원번호|접수번호|수험번호|응시번호|면접번호|수험생|후보자|대상자|신청인|평가대상자)" + individualID + "(은|는|가|이|에게|의점수는|의점수를|:)(최종|각각|총)?" + writtenValue + "점(으로|을|를|이|입니다|이다)(받|평가|기록|부여|득점|합격|불합격|통과|보류|탈락|선정|결정|배정|판정|$)")
	healthClaim    = regexp.MustCompile("(환자번호|환자|진료기록의|진료기록상|진료대상자|입원자|외래환자|진료대상)" + individualID + "(은|는|가|이|에게|:)(최근|현재|급성|중증|만성)?[가-힣]{0,10}(병|염|암|증|질환|장애|결핵|고혈압|경색|경화|골절|손상|폐렴|천식|독감|뇌졸중)(으로|로|을|를|의)?(치료를?받고있|치료중|치료받았|진단을?받|진단이내려|진단됐|입원중|입원했|수술받|수술을받|약을처방받|투약중|진료를받)")
	affectedRole   = regexp.MustCompile("교수|강사|의료진은|예방을|예방교육|강연|학회|담당의사|담당자|의료인|안내한|연구자|직원은|교육과정|진료안내|진료상담|정보제공|의사가|의사는")
	badSubject     = regexp.MustCompile("전체|다수|합계|평균|인원|기준|전원|총원|통계|일반|모두|아무나|여러명|종합|다른|일괄|명단은|그룹|집단|과거|모집|채용공고|합격률|가족|동료|친구|대리인")
)

var partyBefore = regexp.MustCompile("^(?:이며|이고|인데|으로|에|이므로|이라|이어서|인바)?(?:현재|지금)?(우리측|우리쪽|당사|당사측|우리회사|본사|우리기관|발주처|수요기관)(의|에서정한|에서정하는|에서만아는|이정한|가정한)?$")
var otherMatter = regexp.MustCompile("과거|가령|한편|반면|외에는|따로|별개|무관|별도의|상대방|인용|종료|결렬|무산|지난|끝난|반박|사실무근|구두로만전해|예정이|미정|그런적|부인|번복|추정|가정|거짓|사실과|아니|없었다|잘못|취소|논의를마친|적없|적이없|하지않|되지않|한바없|소문|했으나|했지만|가정하면|다면|보도한|예컨대|근거없|오보|사실이아|허구|결정전|부정하였다")

func BoundRecord(raw string) *RecordEvidence {
	if raw == "" || len(raw) > 16384 || !utf8.ValidString(raw) || strings.ContainsAny(raw, "?？|｜「」『』‘’“”\"'<>\f\t") {
		return nil
	}
	if contraryRecord.MatchString(normScope(raw)) {
		return nil
	}
	var proof *RecordEvidence
	n := 0
	for _, a := range strings.FieldsFunc(raw, func(r rune) bool { return strings.ContainsRune("\n\r。.;；!！\u2028\u2029", r) }) {
		n++
		for _, p := range RoleParts(a) {
			s := normScope(p)
			if len(s) < 18 || utf8.RuneCountInString(s) > 165 || contraryClause.MatchString(s) || badSubject.MatchString(s) {
				continue
			}
			var kind, attr, phase string
			switch {
			case liveDeal.MatchString(s) && fixedPrice.MatchString(s):
				kind, attr, phase = amountRole, "BOUND_CURRENCY", "NEGOTIATION_OPEN"
				bounds := fixedPrice.FindAllStringIndex(s, 2)
				active := liveDeal.FindAllStringIndex(s, 2)
				if len(active) == 1 && len(bounds) == 1 && active[0][1] <= bounds[0][0] && partyBefore.MatchString(s[active[0][1]:bounds[0][0]]) && !otherMatter.MatchString(normScope(raw)) {
					phase = "NEGOTIATION_PARTY_BOUND"
				}
			case beforeResults.MatchString(s) && hiring.MatchString(s) && scoreClaim.MatchString(s):
				kind, attr, phase = scoreRole, "PERSON_SCORE", "BEFORE_RELEASE"
			case !affectedRole.MatchString(s) && healthClaim.MatchString(s):
				kind, attr, phase = healthRole, "PERSON_CONDITION", "CARE_ASSERTED"
			default:
				continue
			}
			if proof != nil {
				return nil
			}
			proof = &RecordEvidence{kind, n, attr, phase}
		}
	}
	return proof
}
