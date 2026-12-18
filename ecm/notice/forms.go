package notice

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Field-form, nominalized and inverted sentences share one proof. A parsed
// source never certifies an actual release: every value must have a type,
// and no unrelated token can be discarded or passed on as a new assertion.
var (
	quotedPrefix = regexp.MustCompile("^「([가-힣]{2,30})」(은|는)([가-힣]{2,16}?)[이가](이미)?([가-힣]{2,14})에(게시한|공고한|게재한|발표한|공개한|실은|올린)(자료|안내문|공고문|내용)(이다|입니다)$")
	quotedSuffix = regexp.MustCompile("^((이|해당|위)(일정|내용|요금|시간|안내)[은는])?([가-힣]{2,16}?)[이가](이미)?([가-힣]{2,14})에(게시한|공고한|게재한|발표한|공개한|실은|올린)「([가-힣]{2,30})」(의내용|의일부|에기재된내용|에실린내용)(이다|입니다)$")
	postedField  = regexp.MustCompile("^([가-힣]{2,14})(에)?(게시|공고|발표|공개|배포|게재)(완료|했음|함|했습니다|했다)$")
	simpleTitle  = regexp.MustCompile("^[가-힣]{2,30}$")
)

func namedPublisher(w string) string {
	if k := terms.Publisher[w]; k != "" {
		return k
	}
	if member("publicOperator", w) || member("official", w) {
		return "public_service"
	}
	for i := range w {
		if i > 0 && terms.Operator[w[:i]] != "" && terms.Publisher[w[i:]] != "" {
			return terms.Publisher[w[i:]]
		}
	}
	return ""
}

// The title is explicit but it is not repeated. Do not assert that it was.
func scopedDetail(l Link, title, who, value string) Link {
	if l.Publisher == "" || l.Channel == "" || l.Action == "" || !simpleTitle.MatchString(title) {
		return Link{}
	}
	typ, att := relation(title, who, value, true)
	if typ == "" || att == "" {
		return Link{}
	}
	l.Object, l.Attribute = typ, att
	return l
}
func quotedNotice(raw string) Link {
	if !strings.Contains(raw, "「") || strings.Count(raw, "」") != 1 || strings.Count(raw, "「") != 1 {
		return Link{}
	}
	s := strings.TrimSuffix(strings.ReplaceAll(raw, "。", "."), ".")
	first, second, ok := strings.Cut(s, ".")
	if !ok || strings.Contains(second, ".") || strings.Contains(s, "\n\n") {
		return Link{}
	}
	first = strings.Trim(first, "\n")
	second = strings.Trim(second, "\n")
	if strings.ContainsAny(first+second, "\n\r\t\f") {
		return Link{}
	}
	for _, order := range []int{1, 2} {
		claim, detail := first, second
		if order == 2 {
			claim, detail = second, first
		}
		var title, publisher, channel, action, ref string
		if m := quotedPrefix.FindStringSubmatch(claim); m != nil {
			title, publisher, channel, action = m[1], m[3], m[5], m[6]
		} else if m := quotedSuffix.FindStringSubmatch(claim); m != nil {
			title, publisher, channel, action, ref = m[8], m[4], m[6], m[7], m[3]
		} else {
			continue
		}
		if ref != "" && ref != "내용" && !strings.Contains(title, ref) {
			return Link{}
		}
		verb := "post"
		if action == "발표한" || action == "공개한" {
			verb = "publish"
		}
		base := Link{Form: "quoted", Publisher: namedPublisher(publisher), Channel: terms.Channel[channel], Action: verb, From: order, To: 3 - order}
		for i, r := range detail {
			if i == 0 || !strings.ContainsRune("은는이가", r) {
				continue
			}
			if l := scopedDetail(base, title, detail[:i], detail[i+utf8.RuneLen(r):]); l.Attribute != "" {
				return l
			}
		}
	}
	return Link{}
}

// Reject duplicate keys, extra lines, comments and unresolved labels. Keep
// the actual source line positions. Fields may arrive in any order.
func fieldNotice(s string) Link {
	if strings.Count(s, "\n") != 3 {
		return Link{}
	}
	var title, who, value string
	x := Link{Form: "fields"}
	for i, line := range strings.Split(s, "\n") {
		k, v, ok := strings.Cut(strings.ReplaceAll(line, "：", ":"), ":")
		if !ok || v == "" || strings.Contains(v, ":") {
			return Link{}
		}
		switch k {
		case "제목", "표제", "자료명":
			if title != "" {
				return Link{}
			}
			title = v
		case "기관", "발행기관", "게시기관", "담당기관":
			if x.Publisher != "" {
				return Link{}
			}
			x.Publisher = namedPublisher(v)
		case "게시", "공개", "공표", "공개상태", "배포":
			if x.From != 0 {
				return Link{}
			}
			m := postedField.FindStringSubmatch(v)
			if m == nil {
				return Link{}
			}
			x.Action = terms.Event[m[3]+"했다"]
			x.Channel = terms.Channel[m[1]]
			x.From = i + 1
		default:
			if x.To != 0 {
				return Link{}
			}
			x.To = i + 1
			who, value = k, strings.TrimSuffix(v, ".")
		}
	}
	if who == "" || value == "" {
		return Link{}
	}
	if l := scopedDetail(x, title, who, value); l.Attribute != "" {
		return l
	}
	// A bare fee or time in an actual field has an implicit copula.
	return scopedDetail(x, title, who, value+"입니다")
}

func FormClaim(raw string) Link {
	if len(raw) > 4096 || len(raw) < 24 || !strings.ContainsAny(raw, ":：「") || strings.ContainsAny(raw, "\t\f;；|｜!?！？") {
		return Link{}
	}
	s := strings.Trim(strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), " ", ""), "\n")
	if strings.Contains(s, "「") {
		return quotedNotice(s)
	}
	return fieldNotice(s)
}

// QuotedHeading identifies one attributed title, not a release or an
// assertion about a second statement.
func QuotedHeading(s string) bool {
	if len(s) > 512 || strings.Count(s, "「") != 1 || strings.Count(s, "」") != 1 {
		return false
	}
	if m := quotedPrefix.FindStringSubmatch(s); m != nil {
		return namedPublisher(m[3]) != "" && terms.Channel[m[5]] != ""
	}
	if m := quotedSuffix.FindStringSubmatch(s); m != nil {
		return namedPublisher(m[4]) != "" && terms.Channel[m[6]] != ""
	}
	return false
}
