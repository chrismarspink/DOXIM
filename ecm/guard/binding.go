package guard

import (
	"regexp"
	"strings"
)

// Conditions below refer only to what a clause claims. They never certify a
// law, issuer, legal effect, time or an outside approval. The trial policy
// requires protection when the supplied copy expressly carries a restriction.
const PersonalEntry = "IDENTIFIED_MONETARY_RECORD"
const (
	lawName       = "(?:「[가-힣·]{2,50}(?:법|법률|규칙|령|규정|조례)」|[가-힣]{2,35}(?:법|법률|조례|시행령))"
	provision     = "(?:제[0-9]{1,4}조(?:의[0-9]{1,3})?(?:제[0-9]{1,3}항)?(?:제[0-9]{1,3}호)?)"
	statutoryLink = "(?:및관련(?:규칙|훈령|규정|법령))?(?:에따라|에의하여|에의해|에근거하여|에근거해|에서정한바에따라)"
	documentNoun  = "(?:자료|내용|기록물|보고서|문서|사본|내역|명세|회의록|심사표|명단|결과|원자료|기록|초안|계획서|결정문|목록|의견서|진술서|대장)"
	topicNoun     = "(?:[가-힣]{0,18}" + documentNoun + ")"
	attachedTo    = "(?:(?:에|내에)(?:수록된|포함된|작성된|기재된|첨부된|담긴|실린|기록된|편철된)" + topicNoun + ")?"
	localObject   = "(?:(?:본|이)" + topicNoun + attachedTo + "(?:전체|일체|전부)?(?:에는|에대한|은|는|을|를|이|가))"
	constraint    = "(?:(?:외부|일반|대외)?(?:공개|공표|배포|열람|제공|누설|공시|반출)(?:가|이|을|를)?(?:금지|제한)|비공개의?의무가부과|비밀유지의?의무가부과)"
	currentEffect = "(?:됩니다|된다|되어있습니다|되어있다|되었습니다|되었다)"
	pairedEffect  = "(?:되며|되고|되어있으며|되었으며|되어있고|되고있으며)(?:담당공무원외|담당자외|외부인|권한자외|열람권한자외|관계자외|제삼자|외부|일반인|비인가자)?(?:열람|접근|제공|반출|공개)(?:은|는|이|가|역시)?(?:엄격히|전면)?(?:허용되지않습니다|허용되지않는다|허가되지않습니다|제한됩니다|금지됩니다|금지된다|제한된다)"
)

var articleSyntax = regexp.MustCompile("^" + localObject + lawName + provision + statutoryLink + "(?:(?:현재|현시점에서|일체의|어떠한형태로도)?(?:" + constraint + "(?:" + currentEffect + "|" + pairedEffect + ")))$")
var articleVeto = regexp.MustCompile("참고|관련자료|종전|이전|폐기|일부|수정전|정정|기존|상기|타기관|별도|다른|작년|작년도|전년도|지난|대신|제외|예외|사례|인용|해설|조문|다만|기간|해제|아니|비교|교육자료|문구|보도|당시|시행전|확인중|한시|시점|경과|전까지|이전까지|예정|논의|여부|불명|주장|듯하|확인필요|참조|가상|무효|불확실|추정|판례|종결후|조건부")

func citedOrder(s string) bool {
	return strings.Contains(s, "제") && strings.Contains(s, "조") && articleSyntax.MatchString(s) && !articleVeto.MatchString(s)
}

// Bind an explicit role to an opaque ID and a monetary measure in a single
// predicate. No names, IDs or values are exported or learned. Numbers in a
// neighboring sentence, a different row, or an example are not supporting facts.
const (
	participant = "(?:(?:사업|보험|주민|지원|급여|복지|납세|교통|건축|금융|교육|일반|계약|개인|피해)?(?:민원인|신청인|신청자|수급자|계약자|수혜자|납부자|가입자|피보험자|고객|참여자|근로자|직원|학생|직원번호|사번|학번|대상자|회원|채무자))"
	recKey      = "(?:(?:식별|등록|접수|고유|사원|고객|회원|민원|신청|대상자|사번|학번)?(?:번호|코드|아이디|id)?[:：]?)"
	recID       = "(?:[a-z]{1,6}[-_]?[0-9]{2,10}[-_][0-9]{2,10}|[a-z]{1,6}[-_][0-9]{3,12}|[0-9]{5,12})"
	ownerEnd    = "(?:(?:로|으로)(?:등록된|확인된|식별된))?(?:[가-힣]{2,4}(?:씨|님|학생|직원|회원|고객|과장|대리|주무관))?(?:은|는|이|가|의|에게|에게는|에대한|에대하여)"
	cashField   = "(?:급여|연봉|소득|채무|급여액|과세액|보상금|지급액|수령액|연체액|상환금|체납액|부담금|진료비|수당|환급액|장학금|지급금|지원금|생계비|연금|송금액|수수료|납부액|부과금|지급총액|보험료|대출금|잔액|납입액|청구액|신고액|위로금|산정액|수익금)"
	cashValue   = "(?:[1-9][0-9]{0,11}(?:,[0-9]{3}){0,3}(?:천|백|십)?(?:만|억)?){1,3}원"
	confirmed   = "(?:지급|수령|납부|부과|산정|이체|입금|공제|청구|확정|정산|환급|신고|고지|계상|지출|상환)"
)

var booked = regexp.MustCompile("^" + participant + recKey + recID + ownerEnd + "((?:현재|금년|이번|올해|전년도|지난|[0-9]{4}년)?(?:상반기|하반기|(?:제?[1-4])?분기|[0-9]{1,2}월|연간|월별|의)?(?:실제|본인|개인|정기|월|연간|토지|생계|복지|건강|지방세|고용|임대|원금|이자|장해|근로|기초생활|의료|산재|과태료|보험|도로편입토지|보육|교육비|주거|긴급|기본|보조|대출|직무|소득세|재산세|연말정산)?)" + cashField + "(?:은|는|가|이|으로|로|에대한|총액은)?(?:월|연|연간|매월|총|매달|합계)?" + cashValue + "(?:을|이|의|으로|로|에대해)?(?:이미|전액|정상|일시|일괄)?" + confirmed + "(?:처리|완료|처리완료|한사실이확인)?(?:한다|된다|합니다|됩니다|되었습니다|하였다|되었다|했습니다|됐습니다|했다|됐다|하였습니다)$")
var entryVeto = regexp.MustCompile("예정|예시|교육자료|사례|대상외|해당없|무관|다른|별개|문항|사실아님|참고|가명|가상|연습|견본|누구나|공시한|공고한|공개자료|해당하지|취소|허위|부정확|가정|익명|비식별|아니|모집|조항|방침|고시|정정|보류|철회|제삼자")

func directEntry(s string) bool {
	if !strings.Contains(s, "원") || entryVeto.MatchString(s) {
		return false
	}
	v := booked.FindStringSubmatch(s)
	if len(v) != 2 {
		return false
	}
	return !secondParty.MatchString(v[1])
}

var secondParty = regexp.MustCompile("타인|동료|공문|다른|기업|법인|팀원|사업자|아이디|대신|사번|식별|대리인|대리로|신청인|지원자|당사자|고객|부모|자녀|가족|타사|아동|대상자|직원|상사|담당|이웃|환자|사례|제외|기관|합산|총원|학급|공동|평균|한도|상한|하한|[가-힣]씨")
