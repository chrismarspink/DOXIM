package notice

import (
	"doxim.local/ecm/vote"
	"regexp"
	"strings"
)

var openingPhrase = regexp.MustCompile("확인하실|신청하실|열람하실|이용하실|누구나|참여해|신청해|방문해|안내드|바랍니다|이용하세요|참여하세요|이용가능|신청가능|할수있습니다|하실수있습니다|가능합니다|상시운영|상시공개")
var scopeChange = regexp.MustCompile("개인|국한|대상으로만|일부|승인|지연|제외|제재|후속|별도|추가|이외|외에는|사항만|부인|폐지|고지서|미납|사번|선별|신고|사례|구체적|실제|계약|혼합|신분|정지|의혹|공백|동선|부정|추정|목격|견본|만료|예외|처분|논의|심의|확정|예고|자료만|열람권|경비|감시|보안|첨부|진위|인용|오류|체납|취소|비용은|추후|이견|혐의|상환|적발|근무|보호자|미확|적용여부|질의|신원|원본|가능성|임박|신청인|한정|소득|보수|계좌|금액|일정액")
var innerBreak = strings.NewReplacer(",", "。", "，", "。", ":", "。", "：", "。", "—", "。")

// This only supports short, homogeneous service explanations. Each clause
// must also have positive support. No length extension or sampling.
func WholeService(t string) bool {
	if len(t) < 60 || len(t) > 4096 || !civicText.MatchString(t) || strings.Contains(t, "..") {
		return false
	}
	cl := strings.ReplaceAll(t, " ", "")
	if civicStop.MatchString(cl) || scopeChange.MatchString(cl) || !openingPhrase.MatchString(cl) {
		return false
	}
	v := vote.Assess(innerBreak.Replace(t))
	if v.Short || v.MinO < 10 || v.Grade != "O" || v.Lead < 50 {
		return false
	}
	n, anchor := 0, false
	for _, s := range strings.Split(strings.TrimSuffix(strings.TrimSpace(t), "."), ".") {
		p := strings.ReplaceAll(s, " ", "")
		if len(p) < 27 || len(p) > 465 || !civicEnd.MatchString(p) || (!civicVerb.MatchString(p) && !civicSubject.MatchString(p)) {
			return false
		}
		n++
		if civicRole.MatchString(p) && civicSubject.MatchString(p) && civicVerb.MatchString(p) {
			anchor = true
		}
	}
	return n >= 2 && anchor && vote.LocalEvidence(t).AgainstOpen < 65
}
