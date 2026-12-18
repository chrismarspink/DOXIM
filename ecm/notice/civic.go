package notice

import (
	"doxim.local/ecm/vote"
	"regexp"
	"strings"
)

// CivicEvidence is about the type of speech, never permission to distribute it.
// Treat an outlying sentence as a counterexample to the genre of the whole.
type CivicEvidence struct {
	Sentences int
	Anchor    int
	Kind      string
}

var (
	civicText    = regexp.MustCompile("^[가-힣 ,·.]+$")
	civicRole    = regexp.MustCompile(slot("audience") + "|여러분|누구나|대중|이용객|방문객|관람객|공공|일반인|지역사회|사회적|지역주민|정부|우리기관|누리집|홈페이지|게시판|포털")
	civicSubject = regexp.MustCompile(slot("services") + "|" + slot("procedure") + "|" + slot("benefits") + "|제도|통계|사업|정책|시책|서비스|자료|절차|정보|행정|프로그램|시설|참여|운영|안내|교육|지원|이용|지역|행사|모집|강좌")
	civicVerb    = regexp.MustCompile("확인|안내|참조|이용|참여|제공|운영|도모|실시|시행|지원|추진|열람|공개|발표|알려|강화|개선|노력|신청|증진|기여|확대|공유|공지하|공지했|공지되|게재|게시|발급|배포|접수|통해|참고|이해|예방|보장|진행|마련|혜택|기대|바랍니다|동참|예방|추구|공고|도움|노력|도입|참가|활용|유지|안정|혜택|개최|모집|가능|문의|협조|목적|대상|자세|연계|소통|활성화|알리|누리|관심")
	civicStop    = regexp.MustCompile("신상|개인별|개인의|개별|한사람|실명|명부|등록번호|식별|생년|연락처|주소지|전화번호|인적사항|피의자|피해자|진술|실제|심사|평가|당사자|납부자|회원별|이름|정산|청구액|징수|계좌|부과액|청구인|위치|동선|경호|근무자|공격|내부|해지|폐지|실패|미정|부정|이하생략|익명|가명|위장|사실과|오류|정정|경우에만|경우만|인용|미완|논의|조율|부인|비밀|무효|미게시|게시전|유보|불가|미확|가정|검토|예정|되지않|아닙|아니|의혹|별도첨부|신고자|협의|해제|취소|붙임|원문에는|확정전|공표전|금지|배포전|제한|효력|불명|불확|불분명|미상|해당여부|불투명|미확정|의문|진위|추정|승인전|관계자|명단|재산|점수|인사고과")
	civicEnd     = regexp.MustCompile("(합니다|습니다|됩니다|입니다|드립니다|랍니다|바랍니다|십시오|되었다|했습니다|된다|한다|있다|하였다)$")
)

// The thresholds refer to fixed vote margins, not probabilities.
// Require independent linguistic roles within a sentence. Never join an audience
// from one fragment to a claim of release in another.
func Civic(text string) (CivicEvidence, bool) {
	var none CivicEvidence
	if len(text) < 30 || len(text) > 4096 || !civicText.MatchString(text) || strings.Contains(text, "..") {
		return none, false
	}
	s := strings.ReplaceAll(text, " ", "")
	if civicStop.MatchString(s) {
		return none, false
	}
	var n, anchor int
	for _, p := range strings.Split(strings.TrimSuffix(strings.TrimSpace(text), "."), ".") {
		cl := strings.ReplaceAll(p, " ", "")
		n++
		if len(cl) < 24 || len(cl) > 435 || !civicEnd.MatchString(cl) || !civicVerb.MatchString(cl) {
			return none, false
		}
		if anchor == 0 && civicRole.MatchString(cl) && civicSubject.MatchString(cl) {
			anchor = n
		}
	}
	if anchor == 0 {
		return none, false
	}
	if n == 1 && !(civicPosted(s) && strings.Contains(s, "절차")) {
		return none, false
	}
	v := vote.Assess(text)
	if v.Grade != "O" || v.Short || v.Sentences != n || v.Lead < 40 || v.MinO < 10 {
		return none, false
	}
	return CivicEvidence{n, anchor, "civic_service"}, true
}

var postedEnd = regexp.MustCompile("(게시|게재|공표|공개)(가|를)?(이미)?완료(하였|되었|된상태|했|됐|된것)(습니다|입니다|다)\\.?$")

func civicPosted(s string) bool { return postedEnd.MatchString(s) }
