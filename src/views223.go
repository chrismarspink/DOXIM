package main

import (
	"encoding/json"
	"golang.org/x/text/unicode/norm"
	"html"
	"io"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// Preserve the verbatim view. Never substitute a decoded representation
// for the original bytes or allow it to establish an open grade.
func (b *builder) additionalViews(s, ext string) {
	if b.c.Exclusion != nil {
		return
	}
	view := func(v, k string) {
		if v == s || strings.TrimSpace(v) == "" {
			return
		}
		b.add(v, k)
		b.c.Decoded += len(v)
	}
	switch ext {
	case ".json":
		dec := json.NewDecoder(strings.NewReader(s))
		if !json.Valid([]byte(s)) {
			b.missing("JSON 구문 오류")
			return
		}
		var fields strings.Builder
		for {
			token, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				b.missing("JSON 문자열 해석 실패")
				return
			}
			if str, ok := token.(string); ok {
				fields.WriteString(str)
				fields.WriteByte('\n')
			}
		}
		view(fields.String(), "JSON 문자열")
	case ".xml":
		t, err := extractXML([]byte(s))
		if err != nil {
			b.missing("XML 구문 오류")
		}
		view(t, "XML 해석문")
	case ".html", ".htm":
		view(html.UnescapeString(s), "HTML 문자 참조")
		// No browser is invoked. Active, external or embedded content is outside this pass.
		l := strings.ToLower(s)
		for _, tag := range []string{"<img", "<script", "<svg", "<object", "<iframe", "<canvas", "<embed", "<video", "<audio", "url("} {
			if strings.Contains(l, tag) {
				b.missing("HTML 내 동적 또는 외부 요소")
				break
			}
		}
	default:
		if strings.Contains(s, "&#") || strings.Contains(s, "&commat;") {
			view(html.UnescapeString(s), "문자 참조")
		}
		if strings.Contains(s, `\u0040`) {
			view(strings.ReplaceAll(s, `\u0040`, "@"), "이스케이프 문자")
		}
	}
	if strings.Contains(s, "%40") {
		if t, err := url.PathUnescape(s); err == nil {
			view(t, "URL 문자 참조")
		} else {
			b.missing("URL 문자 해석 오류")
		}
	}
}

// A possible identifier split by row/page is reason to request verification,
// never proof that two different people or cells belong to the same record.
var splitAddress223 = regexp.MustCompile("(?i)[a-z0-9._%+-]+([\\t\\r\\n\\f ]{1,16}@[\\t\\r\\n\\f ]{0,16}|@[\\t\\r\\n\\f ]{1,16})[a-z0-9.-]+[.][a-z]{2,}")

// Only a complete identifier spanning a boundary causes a hold. Do not
// attach it to either owner or treat it as proof of a particular person.
func spansBoundary223(left, right string) bool {
	l := strings.TrimRight(left, " \t\r\n\f")
	r := strings.TrimLeft(right, " \t\r\n\f")
	if len(l) == 0 || len(r) == 0 {
		return false
	}
	l = l[max(0, len(l)-320):]
	r = r[:min(320, len(r))]
	s := l + r
	if strings.Contains(s, "@") {
		for _, x := range email.FindAllStringIndex(s, -1) {
			if x[0] < len(l) && x[1] > len(l) {
				// An address already complete on either side has its own detector.
				// A terminal period or unrelated field cannot make it a split value.
				if email.MatchString(l[x[0]:]) || email.MatchString(r[:x[1]-len(l)]) {
					continue
				}
				return true
			}
		}
	}
	if strings.ContainsAny(s, "0123456789") {
		for _, x := range idsRE.FindAllStringSubmatchIndex(s, -1) {
			if x[4] < len(l) && x[5] > len(l) {
				return true
			}
		}
	}
	return false
}
func removeInvisible223(s string) string {
	if strings.IndexFunc(s, func(r rune) bool { return unicode.Is(unicode.Cf, r) }) == -1 {
		return s
	}
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
}
func (b *builder) detectFragments() {
	if b.c.Exclusion != nil {
		return
	}
	flag := func() {
		b.c.FragmentWarning = true
		b.missing("행·셀 또는 페이지 경계에 분리된 식별정보 단서 · 결합 확인 필요")
	}
	var tail string
	for _, u := range b.doc {
		t := removeInvisible223(norm.NFKC.String(u.text))
		if strings.Contains(t, "@") && strings.ContainsAny(t, "\t\n\r\f ") && splitAddress223.MatchString(t) {
			flag()
			return
		}
		if tail != "" && spansBoundary223(tail, t[:min(320, len(t))]) {
			flag()
			return
		}
		if strings.Contains(t, "@") {
			for i, ch := range t {
				if ch != '\t' && ch != '\n' && ch != '\r' && ch != '\f' {
					continue
				}
				left, right := t[max(0, i-320):i], t[i+1:min(i+321, len(t))]
				if (strings.Contains(left, "@") || strings.Contains(right, "@")) && spansBoundary223(left, right) {
					flag()
					return
				}
			}
		}
		if s := strings.TrimSpace(t); s != "" {
			tail = s[max(0, len(s)-320):]
		}
	}
}
