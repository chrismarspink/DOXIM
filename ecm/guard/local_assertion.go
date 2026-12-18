package guard

import (
	"regexp"
	"strings"
)

// An attributed statement has its own subject, assertion and concrete value.
// Neither identity, address, marks nor excerpts are exported. A contextual
// objection only suspends attribution; it can never create an open decision.
type LocalAssertion struct {
	Kind      string `json:"kind"`
	Unit      int    `json:"unit"`
	Clause    int    `json:"clause"`
	Suspended bool   `json:"suspended,omitempty"`
}

const (
	AtRiskLocation  = "THREATENED_PERSON_CURRENT_LOCATION"
	AttributedScore = "PERSON_RESULT_ASSERTED"
)

func (w *LocalAssertion) Grade() string {
	if w == nil || w.Suspended {
		return ""
	}
	switch w.Kind {
	case AtRiskLocation, ActiveOrder:
		return "C"
	case PersonalEntry, AttributedScore:
		return "S"
	}
	return ""
}
func (p *Proof) validAssertion() bool {
	r := p.Assertion
	return r == nil || ((r.Kind == ActiveOrder || r.Kind == AtRiskLocation || r.Kind == AttributedScore || r.Kind == PersonalEntry) && r.Unit > 0 && r.Unit <= p.Units && r.Clause > 0 && r.Clause <= p.Clauses)
}

const (
	roleName     = "(?:[가-힣]{2,4}씨?|[a-z]{1,3}[-]?[0-9]{1,8}번?|[0-9]{1,8}번?)"
	assessed     = "(?:응시자|지원자|평가대상자|수험생|피평가자|면접자|심사대상자|수험번호|응시번호|지원번호)"
	stage        = "(?:이번|당해|최종|정기|상반기|하반기|금년도|신규)?(?:인사|입사|입학|채용|승진|서류|필기|실기|논술|면접|성과|근무|근무성적|직무)?(?:평가|심사|고사|전형|시험|면접|채점)"
	scoreType    = "(?:점수|총점|평점|득점|성적)"
	attained     = "(?:[1-9][0-9]{0,2}|0)점"
	scoreEnd     = "(?:이다|입니다|이었다|이었습니다|으로(?:기록|기재|확인|확정|산정|집계|평가|등록|채점)(?:했다|됐습니다|하였다|됐다|되었다|했습니다|되었습니다|되었음|됨|된다|되어있다)|을(?:받았다|획득했다|취득했다|받았습니다))"
	activeThreat = "(?:(?:보복|납치|살해|폭력|신변|상해|폭행|테러|생명|지속적|구체적|반복적)(?:의|인|인신변|에대한|을가하는)?)?(?:위협|협박)"
	ongoing      = "(?:을|를)?(?:받고있는|받는중인|받아피신한|받는|에시달리는|에노출된)"
	now          = "(?:현재|현시각|지금|지금이순간|이시각)"
)

var (
	atIssue           = regexp.MustCompile("예시|가정하|가정했|가령|시나리오|모의훈련|연습문제|상황극|교육용|견본|가상사례|가상의|소설|대본|개인정보가림|마스킹|거짓|허위|반박|오보|사실이아|정정|오류|철회|번복|설명용|예제|아니라|잘못된|허구|체류하지않|위협이해소|위협이끝|신변위협없|현재는이동|이전정보|위치가바뀌|잘못기재|무효|답안예|오탈자|사실과다|공식부인|가명처리|점수가아니|다른사람|이사했|그곳을떠|거주지를옮|대피를마|배점표")
	localReject       = regexp.MustCompile("자료형|추정|의혹|지난|과거|당시|어제|작년|일반|평균|기준|합격선|취소|전원|다수|일괄|명단|다른|불명|미상|미정|모름|모른|알수없|확인중|전해|추측|진술|소문|가족|동료|예정|예상|접수처|문의처|공개시설|지원센터|방법|대책|안전수칙|무관|대상은|실제아님|보안교육|수업|전체|공통|본보기|연습|모의|국민을위해|모두|가능성|가해자|관련자|강사|담당자|통계|시설의위치|평가기관|이상인|등의|위치정보|미확인|공개한|이미게시|없(?:다|는)|해당없|보지않|공란|공통|가려짐")
	riskWho           = alternativesFor("safetyWho")
	locationValue     = "(?:[가-힣a-z0-9-]{2,24}(?:관|동|호실|호|리|마을|로|길|구역|실|방|집|센터|층|구|면|읍|번지|숙소|별관|본관|객실|건물|창고|대피소|피난소|쉼터|거처|피신처|보호소|은신처|숙박시설|건물안|건물내))"
	riskSubject       = "(?:" + riskWho + "(?:" + roleName + ")?|[가-힣]{2,4}씨)"
	locationPredicate = "(?:(?:몸을숨긴|피신한|거주하는|머물고있는|은신중인|숨어있는|대피한|체류하는)곳은|(?:의)?(?:현거주지|거처|현재위치|소재지|임시숙소|은신처|대피장소|피신처)(?:는|은|:))"
	riskPrefix        = "(?:(?:" + activeThreat + ongoing + riskSubject + "(?:은|는|이|가|의)?(?:" + now + ")?)|(?:" + riskSubject + "(?:은|는|이|가)(?:현재|계속|직접|반복적으로)?" + activeThreat + "(?:을|를)?(?:받고있으며|받아|받으며|받는중이며|에시달리며|에노출되어),?" + now + "))"
	locationClaim     = regexp.MustCompile("^" + riskPrefix + "(?:" + locationPredicate + "(" + locationValue + ")(?:이다|입니다|임)|(" + locationValue + ")에(?:있다|머물고있다|머물고있습니다|거주한다|숨어있다|피신해있다|대피해있다|체류중이다|체류하고있다|은신중이다))$")
	scoreValue        = regexp.MustCompile("^(?:(?:" + stage + ")(?:에서|중|결과|의|기록상)?)?" + assessed + "(" + roleName + ")(?:(?:의|:)(?:최종|개인별|확정|실제|종합)?(?:" + stage + ")?(?:최종|종합|실제|최종평가|개인별|내부)?" + scoreType + "(?:는|은|가|이|:)|(?:이|가|는|은)(?:" + stage + ")(?:에서|결과))" + attained + scoreEnd + "$")
	roleSwap          = regexp.MustCompile(alternativesFor("safetyWho") + "|" + assessed + "|(?:는|은|이|가)(?:현재|지금)|그사람|제삼자|타인의|관련시설|가상의|안내소|준비실|대상지|그곳|수도권|도시|지역내|어느|모지역|모처")
)

func (p *Proof) observeAssertion(raw, s string, stop rune, idx int, bind Binding) {
	// Negative context before OR after a claim suspends the additional proof.
	// The original safety rules still apply to all statements.
	if !p.ScopeDoubt && atIssue.MatchString(s) {
		p.ScopeDoubt = true
		if p.Assertion != nil {
			p.Assertion.Suspended = true
		}
	}
	if !p.MandateDoubt && (orderContext.MatchString(s) || OrderExpired28.MatchString(s) || crossSpeech64.MatchString(s)) {
		p.MandateDoubt = true
		if p.Assertion != nil && p.Assertion.Kind == ActiveOrder {
			p.Assertion.Suspended = true
		}
	}
	if !p.EntryDoubt && entryVeto.MatchString(s) {
		p.EntryDoubt = true
		if p.Assertion != nil && p.Assertion.Kind == PersonalEntry {
			p.Assertion.Suspended = true
		}
	}
	if p.Assertion != nil && p.Assertion.Kind == AtRiskLocation {
		return
	}
	ownDuty := selfOrder64(raw, s)
	hasCitation := len(s) >= 18 && len(s) <= 520 && citedOrder(s)
	if len(s) < 18 || len(s) > 520 || !hasCitation && !ownDuty && strings.ContainsAny(raw, "「」〈〉《》“”‘’\"'[]〔〕【】<>()（）*○●□·…") ||
		!(stop == 0 || stop == '.' || stop == '。' || stop == '\n' || stop == '\r') {
		return
	}
	// Require full coverage of the assertion. No sentence-wide bag of words.
	var rule string
	if (strings.Contains(s, "위협") || strings.Contains(s, "협박")) && !localReject.MatchString(s) {
		if m := locationClaim.FindStringSubmatch(s); m != nil {
			val := m[len(m)-2] + m[len(m)-1]
			if !roleSwap.MatchString(val) {
				rule = AtRiskLocation
			}
		}
	}
	if rule == "" && (p.Assertion == nil || p.Assertion.Kind == AttributedScore || p.Assertion.Kind == PersonalEntry) && (ownDuty || hasCitation || mandateSyntax.MatchString(s)) {
		rule = ActiveOrder
	}
	if rule == "" && p.Assertion == nil && (directEntry(s) || charge65(s)) {
		rule = PersonalEntry
	}
	if rule == "" && p.Assertion == nil && strings.Contains(s, "점") && !localReject.MatchString(s) {
		if m := scoreValue.FindStringSubmatch(s); m != nil && !roleSwap.MatchString(m[1]) {
			rule = AttributedScore
		}
	}
	if rule == "" {
		return
	}
	p.Assertion = &LocalAssertion{Kind: rule, Unit: p.Units, Clause: idx, Suspended: p.ScopeDoubt || (rule == PersonalEntry && p.EntryDoubt) || (rule == ActiveOrder && p.MandateDoubt) || (bind != nil && !bind(s, rule))}
}
