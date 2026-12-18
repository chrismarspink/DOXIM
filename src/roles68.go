package main

import (
	"doxim.local/ecm/notice"
	"golang.org/x/text/unicode/norm"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// No document names or agency names. Look for role + event + scope, not whether
// a publisher has actually completed an external workflow.
type roles68 struct {
	guide, explicit, individual, adverse, ambiguous bool
	scheduled, limited, purpose                     bool
	at                                              int
}

var general68 = regexp.MustCompile("주민|시민|이용자|방문객|국민|누구나|참여자|대중|일반인|관람|공익|공공|회원|고객|대상|모두|무료|무상|이용객|개방|안내")
var offer68 = regexp.MustCompile("이용|모집|운영|제공|시행|개방|참여|서비스|강좌|상담|지원|신청|대여|행사|접수|교육|열람|예약|배포|게시|발표|공표|정보|조회|관람")
var action68 = regexp.MustCompile("이용|모집|운영|제공|시행|개방|참여|신청|대여|접수|열람|예약|배포|게시|공표|확인|조회|관람|알려|공개|방문|안내|찾아|제출|받을수|수령|참석|진행|발급|사용|배부")
var access68 = regexp.MustCompile("누리집|홈페이지|사이트|현장|전화|온라인|인터넷|방문|창구|접속|안내소|안내판|포털|신청|접수|참여|예약|사무소|누구나|열람|조회|신분증|이용시간|수있")
var order68 = regexp.MustCompile("(법원|재판부|법원의명령).{0,32}(외부|배포|공개|반출|누설|제공).{0,12}(금지|금한다)|(일급|이급|삼급|[ⅠⅡⅢ123]급)비밀")
var qualifier68 = regexp.MustCompile("해제|종료|실효|취소|철회|폐지|인용|교육용|사례|예시|가정|가상|가이드|해당하지|아니다|아니며|없다|다른(문서|자료)|무관|예정|무효|검토중|과거")
var record68 = regexp.MustCompile("(개인별|직원별|신청인별|수강생|해당직원|해당신청인|사번|본인|[가-힣]{2,5}씨의|개별|신청자별|대상자별|환자별|사원번호|학번|직원).{0,60}(점수|평가|사정결과|계좌|성적|평정|임금|근무|소득|잔액|연봉|진단|진료|채무|체납|청구|정산|보험료|검사결과|급여|미납).{0,50}(확정|금액|통보|판정|기재|기록|원|점|등급|등재|지급|미달|수록|첨부|명시|포함|표시)")
var contra68 = regexp.MustCompile("실명|개인별|사번|신분번호|주민등록번호|진료|체납|평정|평가표|성적|계좌|채무|급여|소득|보수액|미납|미공개|비공개|엠바고|배포금지|공개금지|미승인|금지명령|금지한다|보류|예정가격|입찰가|제한구역|비밀|내부|가처분|대외비|미뤄|미룬|미루|미뤘|연기|확정보류|승인전|초안|협의중|검토중|결재|인사고과|신변|위협|협박|위해(를|가|행위|를가|가할|를입|성|우려)|명단|개별기록|비밀번호|패스워드|취약점|신고자|별첨|첨부|붙임|보안|내용삭제|공개전|조건부|승인후|확정전|잠정|검토표|신용등급")
var planned68 = regexp.MustCompile("(공개|게시|발표|공표|배포|발행)(할|될|하기로|가|를|은|는|일|시각|일시|할것으로|일자가)?.{0,10}(예정|전까지|보류|이후|연기|미정|미뤘)|엠바고")
var limit68 = regexp.MustCompile("부서(내|한정|전용)|담당자(만|외)|관계자(만|외)|내부(공유|용|한정|열람)|대외비|열람제한|외부.{0,8}금지|공개금지")
var purpose68 = regexp.MustCompile("(을|를|기)[[:space:]]*위해(서|서도)?([[:space:]]|$)")

func scanRoles68(doc []Unit) roles68 {
	var out roles68
	homogeneous, subject, access := true, false, false
	total := 0
	for i, u := range doc {
		t := norm.NFKC.String(u.text)
		if len(t) > 0 && utf8.RuneCountInString(t) < 5 {
			homogeneous = false
		}
		for _, part := range strings.FieldsFunc(t, func(r rune) bool { return strings.ContainsRune(".!?。？！\r\n;；|", r) }) {
			s := strings.Map(func(r rune) rune {
				if unicode.IsSpace(r) || unicode.In(r, unicode.Cf) {
					return -1
				}
				return unicode.ToLower(r)
			}, part)
			if s == "" {
				continue
			}
			total++
			if ambiguous68.MatchString(s) {
				out.ambiguous = true
			}
			out.purpose = out.purpose || purpose68.MatchString(part)
			out.scheduled = out.scheduled || planned68.MatchString(s)
			out.limited = out.limited || limit68.MatchString(s)
			matchOrder, actual := order68.MatchString(s), record68.MatchString(s)
			if matchOrder || actual {
				if qualifier68.MatchString(s) {
					out.ambiguous = true
				} else {
					if matchOrder && !out.explicit || actual && !out.individual && !out.explicit {
						out.at = i + 1
					}
					out.explicit = out.explicit || matchOrder
					out.individual = out.individual || actual
				}
			}
			if contra68.MatchString(s) || matchOrder || actual {
				out.adverse = true
			}
			if utf8.RuneCountInString(s) < 7 || !action68.MatchString(s) {
				homogeneous = false
			}
			subject = subject || general68.MatchString(s) && offer68.MatchString(s)
			access = access || access68.MatchString(s)
		}
	}
	out.guide = total > 0 && !out.ambiguous && !out.scheduled && !out.limited && !out.adverse && ((homogeneous && subject && access) || (len(doc) == 1 && len(doc[0].text) <= 4096 && notice.WholeService(doc[0].text)))
	return out
}
