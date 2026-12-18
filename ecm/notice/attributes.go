// Package notice tests scope only. It cannot certify publication, issue
// a grade, or authorize an operation.
package notice

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
	"unicode/utf8"
)

//go:embed attributes.json
var attributes []byte

var vocabulary = func() map[string]map[string]bool {
	raw := map[string]string{}
	if err := json.Unmarshal(attributes, &raw); err != nil {
		panic(err)
	}
	out := make(map[string]map[string]bool)
	for k, line := range raw {
		out[k] = map[string]bool{}
		for _, v := range strings.Fields(line) {
			if out[k][v] {
				panic("duplicate notice term: " + k)
			}
			out[k][v] = true
		}
	}
	return out
}()

type Link struct {
	Form          string `json:"form,omitempty"`
	Publisher     string `json:"publisher_type"`
	Object        string `json:"object_type"`
	Channel       string `json:"channel_type"`
	Action        string `json:"action_type"`
	Attribute     string `json:"attribute_type"`
	RepeatedTitle bool   `json:"repeated_title"`
	From          int    `json:"from_clause"`
	To            int    `json:"to_clause"`
}

// Closed, anchored quantity grammars. Do not accept identifiers, free text
// suffixes, actor qualifications, negation or conditional modifiers.
const (
	month   = "(0?[1-9]|1[012])월"
	weekday = "[월화수목금토일]요일"
	hour    = "((오전|오후)(0?[1-9]|1[0-2])|[01]?[0-9]|2[0-3])시([0-5]?[0-9]분|반)?"
	day     = "(" + month + "(([1-9]|[12][0-9]|3[01])일|초|중순|말|(첫|첫째|둘째|셋째|넷째|다섯째)주)?|(매주|격주)?" + weekday + "|평일|주말|매일)"
	moment  = "(" + day + "(" + hour + "|오전|오후)?|" + hour + ")"
)

var (
	timeValue    = regexp.MustCompile("^" + moment + "(부터" + moment + ")?(부터|에|까지|마다)?(열린다|열립니다|진행한다|진행합니다|진행된다|진행됩니다|개최된다|개최됩니다|운영한다|운영합니다|시작한다|시작합니다|마친다|마칩니다|시작된다|시작됩니다|이어진다|이어집니다|계속된다|계속됩니다|한다|합니다|이다|입니다)$")
	transitValue = regexp.MustCompile("^" + hour + "(에)?(출발한다|출발합니다|이다|입니다)$")
	priceValue   = regexp.MustCompile("^((1인|일반|성인|어린이)(당)?|일일|하루)?(무료|[1-9][0-9]{0,4}원)(이다|입니다)$")
	changedOwner = regexp.MustCompile("(다른|별도|별개의|또다른|타기관|외부기관|차기|하청|협력사|위탁사|주관|담당기관|타부서|후원|별첨|붙임|부록|첨부|새로운|신규|별건|기존과달리|상대방|관계사|소관)|(기관|센터|재단|사업소|협회|회사|부서|관리자|강사|관장|공사|위원회|주최측|운영자|사무국|도서관|박물관|구청|군청|시청|교육청|학교)(에서|의|측|소속|관할|주관|담당|에게|이|가|은|는)")
	completed    = regexp.MustCompile("(게시|발표|공표|공개|게재|발간|배포|공지|공고|고시|등록|등재|수록)(했|하였|되었|됐)(다|습니다)|(올렸|실었)(다|습니다)")
)

func take(s string, words map[string]string, particles string) (string, string) {
	for i, r := range s {
		if strings.ContainsRune(particles, r) && words[s[:i]] != "" {
			return words[s[:i]], s[i+utf8.RuneLen(r):]
		}
	}
	return "", ""
}
func source(s string) (string, string) {
	if kind, rest := take(s, terms.Publisher, "이가은는"); kind != "" {
		return kind, rest
	}
	for i, c := range s {
		if terms.Operator[s[:i]] != "" {
			if k, t := take(s[i:], terms.Publisher, "이가은는"); k != "" {
				return k, t
			}
		}
		if strings.ContainsRune("이가은는", c) && vocabulary["official"][s[:i]] {
			return "public_service", s[i+utf8.RuneLen(c):]
		}
	}
	return "", ""
}
func event(s string) (string, string) {
	if k, verb := take(s, terms.Channel, "에"); k != "" {
		return k, terms.Event[verb]
	}
	for i := range s {
		if vocabulary["medium"][s[:i]] {
			for _, p := range []string{"으로", "로"} {
				if verb, ok := strings.CutPrefix(s[i:], p); ok {
					return "notice", terms.Event[verb]
				}
			}
		}
	}
	return "", ""
}

// Canonical type aliases require an exact repeated title when the
// term in the second clause differs. Parent types cannot name a new owner.
func related(name, subject string, heading bool) bool {
	if name == subject {
		return true
	}
	for i := range name {
		if i > 0 && !rootPrefix(name[:i], 2) {
			continue
		}
		tail := name[i:]
		if vocabulary["events"][tail] && (tail == subject || heading && vocabulary["aliases"][tail+":"+subject]) {
			return true
		}
	}
	return false
}
func rootPrefix(s string, depth int) bool {
	if vocabulary["modifiers"][s] {
		return true
	}
	if depth <= 1 {
		return false
	}
	for i := range s {
		if i != 0 && vocabulary["modifiers"][s[:i]] && rootPrefix(s[i:], depth-1) {
			return true
		}
	}
	return false
}
func root(s string, depth int) bool {
	if vocabulary["events"][s] {
		return true
	}
	for i := range s {
		if i > 0 && vocabulary["events"][s[i:]] && rootPrefix(s[:i], depth) {
			return true
		}
	}
	return false
}

// The second subject must be a literal part of a registered object, not
// just a semantically close word. A timetable has typed first/last services.
func relation(obj, subject, value string, heading bool) (string, string) {
	if subject == "" || value == "" {
		return "", ""
	}
	if (obj == "운행시간표" || obj == "배차시간표" || obj == "대중교통운행시간표") && vocabulary["vehicles"][subject] && transitValue.MatchString(value) {
		return "timetable", "service_time"
	}
	if heading && vocabulary["services"][subject] && (value == "무료다" || value == "무료이다" || value == "무료입니다") {
		for suffix := range vocabulary["serviceDetails"] {
			if item, ok := strings.CutSuffix(obj, suffix); ok && strings.HasSuffix(item, subject) {
				prefix := strings.TrimSuffix(item, subject)
				if prefix == "" || rootPrefix(prefix, 2) {
					return "service", "fee_exemption"
				}
			}
		}
	}
	if vocabulary["fees"][subject] {
		item := strings.TrimSuffix(obj, "표")
		service, ok := strings.CutSuffix(item, subject)
		if ok && (service == "" || vocabulary["services"][service]) {
			if attr := feeValue(value); attr != "" {
				return "fare", attr
			}
		}
	}
	if heading {
		if typ, attr := composed(obj, subject, value); typ != "" {
			return typ, attr
		}
	}
	if !timeValue.MatchString(value) {
		return "", ""
	}
	for k := range obj {
		if k == 0 || !vocabulary["time"][obj[k:]] {
			continue
		}
		name := obj[:k]
		if !root(name, 2) {
			continue
		}
		if related(name, subject, heading) || subject == obj {
			return "calendar", "time"
		}
	}
	return "", ""
}

// An exact publication claim with an extra unbound statement must not
// silently fall through to the broad public information heuristics.
func (l Link) Unbound() bool {
	return l.RepeatedTitle && l.Action != "" && l.Attribute == ""
}

func bind(s, tail, heading string) (Link, bool) {
	var pending Link
	kind, rest := source(s)
	if kind == "" && heading != "" {
		for pos, c := range s {
			if strings.ContainsRune("이가은는", c) && member("publicOperator", s[:pos]) {
				kind, rest = "public_service", s[pos+utf8.RuneLen(c):]
				break
			}
		}
	}
	if kind == "" {
		return Link{}, false
	}
	for i, c := range rest {
		if i == 0 || (c != '을' && c != '를') {
			continue
		}
		obj := rest[:i]
		if heading != "" && obj != heading {
			continue
		}
		medium, verb := event(rest[i+utf8.RuneLen(c):])
		if medium == "" || verb == "" || verb == "passive" {
			continue
		}
		if heading != "" {
			pending = Link{Publisher: kind, Channel: medium, Action: verb, RepeatedTitle: true, From: 1, To: 2}
		}
		for j, ch := range tail {
			if j == 0 || !strings.ContainsRune("은는이가", ch) {
				continue
			}
			entity, field := relation(obj, tail[:j], tail[j+utf8.RuneLen(ch):], heading != "")
			if entity != "" {
				return Link{Publisher: kind, Object: entity, Channel: medium, Action: verb, Attribute: field, RepeatedTitle: heading != "", From: 1, To: 2}, true
			}
		}
	}
	return pending, false
}

// Analyze consumes all of the title, actor, object, channel, predicate and
// dependent clause. A competing possessor inside the clause is a veto.
// Limited to short plain notices; no sampling, no crosses over cells or pages.
func Analyze(raw string) (Link, bool) {
	if len(raw) < 24 || !strings.ContainsAny(raw, ".。！？!?;；\n\r") {
		return Link{}, false
	}
	if ownerChanged(raw) {
		return Link{}, true
	}
	if len(raw) > 4096 {
		return Link{}, false
	}
	if l := serviceClaim(raw); l.Attribute != "" {
		return l, false
	}
	if l := FormClaim(raw); l.Attribute != "" {
		return l, false
	}
	text := strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n")
	text = strings.Trim(text, " \n")
	// Only a single terminal delimiter on the heading is layout. The
	// remaining heading still has to equal the complete published object.
	decorated := false
	if head, body, ok := strings.Cut(text, "\n"); ok {
		line := strings.TrimRight(head, " ")
		end, n := utf8.DecodeLastRuneInString(line)
		if strings.ContainsRune("-—–:：", end) {
			head = strings.Trim(line[:len(line)-n], " ")
			if head == "" || strings.ContainsAny(head, "\t\f.。") {
				return Link{}, false
			}
			text = head + "\n" + body
			decorated = true
		}
	}
	s := strings.ReplaceAll(strings.ReplaceAll(text, " ", ""), "。", ".")
	a, b, ok := strings.Cut(s, ".")
	if !ok {
		return Link{}, false
	}
	whole := strings.ReplaceAll(a, "\n", "")
	tail := strings.ReplaceAll(strings.TrimSuffix(b, "."), "\n", "")
	if tail == "" || !completed.MatchString(whole) {
		return Link{}, false
	}
	exact := !strings.Contains(s, "\n\n") && !strings.Contains(tail, ".")
	for _, r := range s {
		if r != '.' && r != '\n' && (r < '가' || r > '힣') && (r < '0' || r > '9') {
			exact = false
			break
		}
	}
	if exact && !decorated {
		if x, ok := bind(whole, tail, ""); ok {
			return x, false
		}
	}
	head, body, ok := strings.Cut(a, "\n")
	if ok && head != "" {
		detail := tail
		if !exact {
			detail = ""
		}
		x, _ := bind(strings.ReplaceAll(body, "\n", ""), detail, head)
		return x, false
	}
	return Link{}, false
}

// Scan the actual clause boundaries, including soft-wrapped words within
// a sentence. Finding a later "published" verb cannot erase intervening
// ownership changes. Do not use this negative check as positive evidence.
func ownerChanged(raw string) bool {
	var seen bool
	strip := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r == ' ' || r == '\r' || r == '\n' || r == '\t' || r == '\u00a0' || r == '\u200b' || r == '\u2060' || r == '\u3000' || r == '\ufeff' {
				return -1
			}
			return r
		}, s)
	}
	check := func(sentence string) bool {
		s := strip(sentence)
		if seen && changedOwner.MatchString(s) {
			// A complete, independently expressed, recognised copy can have its
			// own scope. Unbound possessors never inherit the earlier grant.
			_, rest := source(s)
			independent := false
			for i, c := range rest {
				if (c == '을' || c == '를') && terms.Object[rest[:i]] != "" {
					m, v := event(rest[i+utf8.RuneLen(c):])
					if m != "" && v != "" && v != "passive" {
						independent = true
						break
					}
				}
			}
			if !independent {
				return true
			}
		}
		if !seen && completed.MatchString(s) {
			seen = true
		}
		return false
	}
	start := 0
	for idx, r := range raw {
		if strings.ContainsRune(".。!?！？;；|｜\f\u2028\u2029", r) || (r == '\n' || r == '\r') && strings.HasSuffix(strings.TrimRight(raw[start:idx], " \t"), "다") {
			if check(raw[start:idx]) {
				return true
			}
			start = idx + utf8.RuneLen(r)
		}
	}
	return check(raw[start:])
}
