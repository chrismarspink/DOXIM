package guard

import (
	"regexp"
	"strings"
)

// The trial policy covers a current restriction on this copy. An invitation
// to handle another object, an example and an unknown expiry do not prove it.
// Every span must be consumed in order. "해당" alone is not a reference
// back to this file. No document names, keys or quotation text are exported.
const (
	owner64     = "(?:본|이|현재의|지금열람중인|귀하가열람중인|현재열람중인)"
	role64      = "(?:(?:결과|검토|회의|심의|계약|업무|연구|기술|행정|의결|감사|조사|정책|실험|기초|산출|관리|정산|인사|평가|판정|접수|통계|교육|기록|특별|정보|분석|결산|시설|재정|보안|점검){0,3})"
	object64    = "(?:문서|문건|보고서|보고|명세서|기록물|공문|안건|회의록|기록|사본|파일|자료|원문|원본|결정문|조서|내역서|조사서|계약서|판본|통지서|계획서|목록|원자료|원고|명부|대장|도면)"
	target64    = owner64 + role64 + object64 + "(?:의)?(?:전체|전부|전문|일체|전항목|모든부분|모든내용|전페이지)?(?:에대하여|에대해서는|에대한|에대해|에는|에|은|는|이|가|을|를|의)?"
	source64    = "(?:(?:관할|담당|행정|지방|고등|가정)?(?:법원|재판부)|법령|법률|현행법|(?:내부|보안|관리|기관|운영|업무|보호|정보|자료|처리|규제|공개|문서|취급|기록){0,4}(?:지침|규칙|조례|내규|규정)|「[가-힣·]{2,32}(?:법|령|규정|내규|규칙|조례|지침)」)"
	authority64 = source64 + "(?:" + provision + ")?(?:의|이|가|에서)?(?:내린|발령한|결정한|정한)?(?:보호|비공개|보안|공표금지|배포금지|공개금지)?(?:명령|결정|판결|조치|가처분결정|가처분|처분|재결|지시)?(?:으로|로|에의해|에의하여|에따라|에따른|에근거하여|에근거해|에의거|에의거하여|상)"
	present64   = "(?:지금도|현재로서는|현재|지금|여전히|계속|즉시|현시점에서|일체의|어떠한형태로도|일체|전면|모두|엄격히|명시적으로|일절|원칙적으로|절대|당분간|전면적으로){0,3}"
	channel64   = "(?:(?:외부|일반|대외|제삼자|제3자|외부인|외부기관|불특정다수)(?:에대한|에의|에|에게|로의|로|를통한|의)?)?"
	act64       = "(?:공개|공표|게시|공시|열람|제공|누설|전달|배포|발송|전송|복제|유포|유출|반출|복사|공유|접근)"
	action64    = channel64 + act64 + "(?:(?:및|과|와|이나|또는|나|하거나|·)" + channel64 + act64 + ")?(?:을|를|이|가|은|는|의|에대한|하는것이|하는것을)?"
	predicate64 = "(?:(?:금지|불허|제한|중단)(?:한상태|된상태|되어있는상태|중|조치중)?(?:입니다|이다|다|됩니다|되었습니다|되었다|됐다|되었음|됨|된다|되어있습니다|되어있다|돼있다|되고있습니다|되고있다|합니다|한다|했습니다|하였다|하고있다|하고있습니다)|허용(?:되지않|하지않)(?:습니다|는다)|할수없(?:다|습니다)|해서는안(?:된다|됩니다))"
	operative64 = "(?:금지|제한|중단)(?:하는|할것을|하라는)?(?:명령|결정|처분|조치|의무|판결|가처분)(?:이|가|은|는|을|를)?" + present64 + "(?:발효중|유효|적용중|시행중|유지중|효력중|발령되었|내려졌|내려져있|적용된|적용되고있|부과되었|효력을가지고있|효력이있|유지되고있|발령된상태|유지한|유지하고있)(?:다|하다|이다|습니다|합니다|입니다)"
	command64   = "(?:금지|중단|제한)(?:할것을|하라고|하도록)(?:명령|명)(?:한다|합니다|하였다|하였습니다)"
)

var orderShape64 = regexp.MustCompile("^" + present64 + "(?:(?:" + authority64 + present64 + target64 + "|" + target64 + present64 + authority64 + ")" + present64 + action64 + present64 + "(?:" + predicate64 + "|" + operative64 + ")|" + target64 + present64 + action64 + present64 + "(?:" + command64 + "|" + operative64 + "))$")
var timeVeto64 = regexp.MustCompile("한때|종전|이전|당시|앞으로|추후|예정|논의|잠정|만약|여부|타기관|다른|관련자료|해당|조건부|한정|일부|폐기|기존|만료|무효|보류|가능성|해제|별도|단서|부록|별첨|첨부|인용|예시|수정전|가정하|가정한|오류|사실이아|아닌|바뀐|효력없|제외|전례")
var crossSpeech64 = regexp.MustCompile("라고(?:적혀|기재|명시|쓰여|말했|주장)|문구를(?:인용|옮긴|옮겨|그대로)|예문|종전문구|타기관의|안내문에나오는|문구에불과|인용문|적용대상이아|결정된바없")

func selfOrder64(raw, s string) bool {
	if len(s) < 24 || len(s) > 520 || strings.ContainsAny(raw, "?!？！”“‘’<>[]()（）*○●□…『』\"'") || timeVeto64.MatchString(s) {
		return false
	}
	if !(strings.Contains(s, "금지") || strings.Contains(s, "제한") || strings.Contains(s, "불허") || strings.Contains(s, "중단") || strings.Contains(s, "허용") || strings.Contains(s, "없") || strings.Contains(s, "안됩")) {
		return false
	}
	return orderShape64.MatchString(s) || linked65(s)
}
