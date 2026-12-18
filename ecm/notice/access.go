package notice

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The phrase "anyone can read" describes an audience. It does not bind
// an unrelated object or a different edition to the publication event.
// Every result from this check is negative or neutral, never a grant.
var (
	readAccess = regexp.MustCompile("(누구나|모든시민이|일반인도|국민모두가|제한없이|회원가입없이|로그인없이|일반에|어느분이나|시민모두가|시민누구나)")
	accessVerb = regexp.MustCompile("(열람|이용|조회|확인|검색|다운로드|내려받|읽을|볼수|보실|접근|출력|받을|보기가능)")
	blankForm  = regexp.MustCompile("^(작성|입력|기입|기재)(한|된)(내용|값|항목|사항)(은|이|도)?(전혀|하나도)?(없으며|없고|없어|없는)(서식은|양식은)?$")
	measure    = regexp.MustCompile("([0-9]{1,14}|[영일이삼사오육칠팔구십백천만억조]{1,14})([.][0-9]+)?(천|백|만|억|조)?(점|등|위|원|퍼센트|%)")
	evaluation = regexp.MustCompile("평균|중앙값|분산|백분위|표준편차|최고점|최저점|합계|평점")
	people     = regexp.MustCompile("응시자|입학생|본인|지원자|근로자|피평가자|수험생|선발자|학급|합격자|수강생|참가자|직원|환자|환우|회원|학생|작업자")
)

func compactAccess(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
}

// Keep the literal token sequence. A shared suffix such as '신청방법'
// cannot link two separate services to the same grant.
func publicationHead(s string) string {
	if _, rest := source(s); rest != "" {
		s = rest
	}
	for i, r := range s {
		if i == 0 || !strings.ContainsRune("을를", r) {
			continue
		}
		t := s[i+utf8.RuneLen(r):]
		if terms.Event[t] != "" {
			return s[:i]
		}
		if m, v := event(t); m != "" && v != "" {
			return s[:i]
		}
	}
	return ""
}

func differentObject(s, head string) bool {
	loc := readAccess.FindStringIndex(s)
	if loc == nil || !accessVerb.MatchString(s[loc[1]:]) {
		return false
	}
	// Remove an actual medium and one audience marker, never an arbitrary prefix.
	prefix := s[:loc[0]]
	if blankForm.MatchString(prefix) && (strings.HasSuffix(head, "빈서식") || strings.HasSuffix(head, "빈양식")) {
		prefix = ""
	}
	s = prefix + s[loc[1]:]
	hits := accessVerb.FindAllStringIndex(s, -1)
	if len(hits) == 0 {
		return false
	}
	subj := s[:hits[len(hits)-1][0]]
	same := func(obj string) bool {
		if obj == "" || obj == "바로" || obj == "자유롭게" || obj == "무료로" || obj == "쉽게" {
			return true
		}
		if head == "" {
			return false
		}
		for _, p := range []string{"을", "를", "은", "는", "도", "이", "가", ""} {
			if obj == head+p || obj == head+"자료"+p {
				return true
			}
		}
		return false
	}
	if same(subj) {
		return false
	}
	// Do not greedily consume the first syllable of 도서 or 로봇 as a particle.
	for channel := range terms.Channel {
		if rest, ok := strings.CutPrefix(subj, channel); ok {
			for _, particle := range []string{"에서", "에서도", "에", "로", "으로"} {
				if obj, ok := strings.CutPrefix(rest, particle); ok && same(obj) {
					return false
				}
			}
		}
	}
	return true
}

// Audit the full unit. Positions are 1-based nonempty clauses. A group
// statistic can disclose one person's result. The text alone does not
// attest to cohort size or the publication status of an extra event.
func AccessGap(raw string) (int, string) {
	n := 0
	published := false
	anchor := ""
	scan := func(s string) string {
		s = compactAccess(s)
		if s == "" {
			return ""
		}
		n++
		eventFound := completed.MatchString(s)
		if evaluation.MatchString(s) && people.MatchString(s) && measure.MatchString(s) {
			return "AGGREGATE_SCOPE_UNVERIFIED"
		}
		if published && differentObject(s, anchor) {
			return "AUDIENCE_OBJECT_UNBOUND"
		}
		if eventFound {
			h := publicationHead(s)
			if published && measure.MatchString(s) && (h == "" || h != anchor) {
				return "INDEPENDENT_VALUE_UNVERIFIED"
			}
			published = true
			anchor = h
		}
		return ""
	}
	start := 0
	for i, r := range raw {
		if r == '.' && i > 0 && i+1 < len(raw) && raw[i-1] >= '0' && raw[i-1] <= '9' && raw[i+1] >= '0' && raw[i+1] <= '9' {
			continue
		}
		if strings.ContainsRune(".。!！?？;；|｜\t\f\u2028\u2029", r) || (r == '\n' || r == '\r') && strings.HasSuffix(strings.TrimRight(raw[start:i], " \t"), "다") {
			if reason := scan(raw[start:i]); reason != "" {
				return n, reason
			}
			start = i + utf8.RuneLen(r)
		}
	}
	reason := scan(raw[start:])
	return n, reason
}
