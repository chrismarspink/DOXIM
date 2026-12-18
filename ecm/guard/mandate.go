package guard

import "regexp"

// Classification under the configured trial policy, never a legal finding.
// Parse only a present, affirmative constraint on THIS copy. No proximity
// inference across sentences, titles, pasted citations or quoted examples.
const ActiveOrder = "ACTIVE_DISCLOSURE_ORDER"
const (
	thisCopy  = "(?:(?:본|이|현재의)(?:문서|문건|파일|사본|보고서|자료|기록|원고|기록물|판본)(?:의)?(?:모든내용|전부|전체|전문|전항목|모든부분)?(?:에대해서는|에대하여|에대한|에대해|에관하여|에는|에|을|를|은|는|이|가|의)?(?:걸쳐)?)"
	duty      = "(?:(?:공개|공개의|공개를|열람|열람을|제공|제공을|누설|누설을|배포|배포를|반출|반출을|유출|유출을)(?:금지|금지하는|금지한|제한|제한하는|제한한)|비공개|비밀유지|비밀보호)"
	authority = "(?:(?:현행|관련)?(?:법률|법령|법원|재판부|사법적|특별법|법적|법규)(?:상|의|에따른|에따라|에서내린|이내린|으로)?)"
	kind      = "(?:(?:의무|명령|판결|결정|강제규정|조항|가처분)(?:의|이|가|을|를|은|는)?)"
	force     = "(?:(?:지금도|현재|아직|지금|계속)?(?:유효한|유효하게|효력이있는|효력중인|시행중인|유효하게적용되는|유효기간중인)?)"
	operative = "(?:(?:지금도|현재|계속|여전히)?(?:적용(?:을받습니다|을받는다|을받고있습니다|된다|됩니다|되고있습니다|되고있다|중이다|중입니다|대상이다|대상입니다|범위내에있습니다|범위내에있다)|발효중이다|효력(?:이있|을발휘하고있|을유지하고있|을갖고있)(?:습니다|다)|효력을가진다|유효하다|유효합니다|대상(?:에해당합니다|에해당한다|이다|입니다)|구속된다|구속됩니다|적용받습니다))"
)

var mandateSyntax = regexp.MustCompile("^(?:" + thisCopy + force + authority + force + duty + kind + "|" + force + authority + force + duty + kind + thisCopy + ")" + operative + "$")
var orderContext = regexp.MustCompile("효력이없|효력은없|해당하지|적용되지|적용하지|해제|효력정지|기한경과|적용여부|내용과다|사실아님|인용|해설|교육용|학습용|가정|예시|연습|샘플|연습용|가상|예문|부정확|입력예|무관한|정정|반례|문장분석|사실과다르|철회|취소|실효|오류|항고중|보류중|기각|폐기|예정|논의중|가상상황|효력상실|효력을잃|잘못|대본|소설|보기문장|이전판")
