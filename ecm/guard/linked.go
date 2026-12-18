package guard

import (
	"regexp"
	"strings"
)

// A clause may end in a connective. The following span must also be a
// protective action, and must consume the rest of the sentence. Do not infer
// from declarations about annexes, hypothetical rules or quoted speech.
const (
	activeDuty65 = "(?:금지|제한|중단|불허)(?:명령|결정|조치|처분|의무|가처분)(?:이|가|은|는)?(?:직접|이미|계속|현재|지금|즉시|명시적으로|정식으로|분명히|계속하여){0,3}(?:부과되어있|발효중이|발효되어있|적용중이|유효하|시행중이|집행중이|내려져있|적용되고있|발령되어있|유지되고있|유지된|효력이있|효력을갖|효력을가지고있|효력중이|발령된상태이|유지중이|적용된|발효된|발령됐|적용됐|확정됐|부과됐)"
	ending65     = "(?:다|습니다|합니다|며|으며|고|므로|으므로|니|으니|기에|때문에|어서|아)"
	current65    = "(?:현재|지금|오늘부터|현시각부터|이시각부터|지금부터|즉시|당장|계속)"
	order65      = "(?:금지|불허|제한|중단)(?:되며|되었으며|됐으며|되어있으니|되어있으므로|되므로|되니|합니다|한다|하며|하고|되어|된다|됩니다|입니다|된상태입니다)"
	actor65      = "(?:(?:지정된|해당|승인된|허가된|수신|기관|지정)?(?:담당자|관계자|수신자|담당부서|수신처|수신기관|기관|직원|관리자|취급자|제삼자|제3자|외부인|담당직원|권한자|당사자|수신인|외부|내부|관계부서)(?:는|은|이|가|외에|외|외의|이외|외에는|에게|에|으로|로의)?){0,2}"
	follow65     = actor65 + present64 + "(?:내부|외부로의|외부에대한|추가|즉각|외부|대외|보안|비밀유지|문서보호|기록보호)?(?:" + action64 + "|(?:보안|보호|관련)?조치(?:를|는|가|의)?)" + present64 + "(?:즉각|즉시|반드시|절대로|엄격히)?(?:엄금|불허|중단|제한|금지|유지|이행|준수|시행|차단|통제|실시|보류)(?:합니다|한다|된다|됩니다|하십시오|하세요|바랍니다|하시기바랍니다|해주시기바랍니다|해야합니다|하여야합니다|해야한다|하여야한다|할것|요망)"
)

var linkedOrder65 = regexp.MustCompile("^(" + present64 + target64 + present64 + action64 + present64 + ")(" + activeDuty65 + ending65 + "|" + order65 + ")(,?" + follow65 + ")?$")
var hasTime65 = regexp.MustCompile(current65)
var finalVerb65 = regexp.MustCompile("(?:다|니다)$")

func linked65(s string) bool {
	m := linkedOrder65.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	if m[3] == "" && !finalVerb65.MatchString(m[2]) {
		return false
	}
	if m[3] != "" && finalVerb65.MatchString(m[2]) {
		return false
	}
	// Bare restrictions need a current time anchor and a second control duty.
	return strings.Contains(m[2], "명령") || strings.Contains(m[2], "결정") || strings.Contains(m[2], "의무") || strings.Contains(m[2], "처분") || strings.Contains(m[2], "조치") || m[3] != "" && hasTime65.MatchString(m[1])
}

// Monetary records require a single role-bound ID, a finalized field, a
// concrete amount, and a factual ending. A due date alone proves nothing.
const (
	holder65    = "(?:고객|회원|민원|환자|신청인|수강생|학생|수급자|직원|대상자|납부자|수혜자|가입자|피보험자|이용자|사원|대출자|채무자|지원자|임직원|당사자|계약자|세대주|구독자|개인|근로자|소비자|조합원|훈련생|납세자|거래자|사업자|이용객|차주)(?:식별|등록|접수|고유)?(?:번호|코드|아이디|id)[:：]?"
	code65      = "(?:[a-z]{1,6}[-_]?[0-9]{2,10}(?:[-_][a-z0-9]{1,10}){0,2}|[0-9]{5,12})"
	period65    = "(?:(?:[12][0-9]{3}년(?:도)?|올해|금년|이번|해당|지난)?(?:(?:1[0-2]|0?[1-9])월|제?[1-4](?:분기|학기)|상반기|하반기|달)?(?:분|의)?)?"
	category65  = "(?:학비|진료비|수강료|이용료|사용료|납부금|연체료|정산금|부담금|월급|지원금|보조금|수당|월세|교통비|장학금|보험료|진료|연금|대여료|입원비|의료비|장려금|등록금|급여|청구|청구금|상환|환급|납부|보상금|지급|지급금|대금|세금|위약금)"
	value65     = "(?:액|금액|총액|청구액|지급액|납부액|부과액|환급액|상환액|결정액|지급금액|청구금액|납부금액)"
	final65     = "(?:최종)?(?:확정|확정된|결정된|결정)"
	amount65    = "(?:[1-9][0-9]{0,11}|[1-9][0-9]{0,2}(?:,[0-9]{3}){1,3})(?:만|천|백만|억)?원"
	due65       = "(?:이(?:며|고)|으로(?:서|확정되었으며|확정됐으며))[,]?(?:납입|납부|지급|입금|송금|상환|청구|결제|수납)(?:기한|예정일|기일|마감일|일자|일)(?:은|는|이|가)(?:이달|당월|다음달|이번달|오는|금월|익월|(?:[12][0-9]{3}년)?(?:0?[1-9]|1[0-2])월)(?:말일|말|(?:0?[1-9]|[12][0-9]|3[01])일)(?:까지)?(?:입니다|이다)"
	finalized65 = "(?:이다|입니다|임|으로(?:이미|금일|최종|오늘)?(?:결정|청구|지급|정산|입금|확정|승인)?(?:고지서가|청구서가|결정문이|명세서가)?(?:고지|송부|발송|통보|통지|확정|지급|입금|산정|정산|부과|결정|승인)(?:처리)?(?:했다|되었다|하였다|되었습니다|하였습니다|했습니다|됐다|됐습니다|되었음|됨))"
)

var boundCharge65 = regexp.MustCompile("^" + holder65 + code65 + "(?:의|에게|에대한)" + period65 + "(?:당사자의|개인별|본인|개인의|금월분|개인)?(?:" + category65 + final65 + value65 + "|" + final65 + category65 + value65 + "|" + category65 + value65 + "(?:은|는|이|가)?" + final65 + "(?:내역|금액)?)(?:은|는|이|가|:)?" + amount65 + "(?:" + due65 + "|" + finalized65 + ")$")

func charge65(s string) bool {
	return strings.Contains(s, "원") && !entryVeto.MatchString(s) && boundCharge65.MatchString(s)
}
