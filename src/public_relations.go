package main

import (
	"doxim.local/ecm/notice"
	"golang.org/x/text/unicode/norm"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

var publicationTerms = notice.Vocabulary()

// Each claim must cover its sentence exactly. No substring, topic inheritance,
// inference across hard separators or approval decision. No raw values in logs.
type publicRelation struct {
	Sentence int    `json:"sentence"`
	Actor    string `json:"actor,omitempty"`
	Subject  string `json:"subject,omitempty"`
	Object   string `json:"object"`
	Channel  string `json:"channel"`
	Event    string `json:"event"`
}

func matchNotice(s string, n int) (publicRelation, bool) {
	var r publicRelation
	for _, c := range s {
		if c != ' ' && (c < '가' || c > '힣') {
			return r, false
		}
	}
	s = strings.ReplaceAll(s, " ", "")
	// Consume a complete dictionary term and a grammatical particle.
	// A prefix match inside another word cannot stand for a complete role.
	take := func(dict map[string]string, particles string) string {
		for i, c := range s {
			if strings.ContainsRune(particles, c) {
				if code := dict[s[:i]]; code != "" {
					s = s[i+len(string(c)):]
					return code
				}
			}
		}
		return ""
	}
	d := publicationTerms
	// A passive sentence specifies whose service is mentioned. It does not
	// identify who published the information. A qualified phrase must be fully
	// consumed as one typed subject and one informational object.
	if passive, ok := passiveNotice(s, n); ok {
		return passive, true
	}
	r.Sentence = n
	r.Actor = take(d.Publisher, "은는이가")
	if r.Actor == "" {
		// Only registered establishment qualifiers may precede a service institution.
		// No arbitrary prefix is consumed and no role crosses a sentence boundary.
		before := s
		for i := range before {
			if d.Operator[before[:i]] == "" {
				continue
			}
			s = before[i:]
			role := take(d.Publisher, "은는이가")
			if role == "library" || role == "culture" || role == "garden" || role == "sports" {
				r.Actor = role
				break
			}
		}
		if r.Actor == "" {
			return r, false
		}
	}
	r.Object = take(d.Object, "을를")
	if r.Object == "" {
		for i, a := range s {
			if (a == '을' || a == '를') && notice.ServiceObject(s[:i]) {
				r.Object = "service_attribute"
				s = s[i+utf8.RuneLen(a):]
				break
			}
		}
	}
	if r.Object == "" {
		return r, false
	}
	r.Channel = take(d.Channel, "에")
	if r.Channel == "" {
		return r, false
	}
	r.Event = d.Event[s]
	return r, r.Event != "" && r.Event != "passive"
}

func passiveNotice(s string, n int) (publicRelation, bool) {
	d := publicationTerms
	var out publicRelation
	for i, ch := range s {
		if ch != '에' {
			continue
		}
		voice := d.Event[s[i+len("에"):]]
		if voice != "passive" {
			continue
		}
		clause := s[:i]
		for j, mark := range clause {
			if !strings.ContainsRune("은는이가", mark) {
				continue
			}
			channel := d.Channel[clause[j+len(string(mark)):]]
			if channel == "" {
				continue
			}
			subject := clause[:j]
			for k := range subject {
				if k == 0 {
					continue
				}
				object := d.Object[subject[k:]]
				if object == "" {
					continue
				}
				venue := strings.TrimSuffix(subject[:k], "의")
				role := d.Publisher[venue]
				if role == "" {
					for h := range venue {
						if d.Operator[venue[:h]] == "" {
							continue
						}
						cat := d.Publisher[venue[h:]]
						if cat == "library" || cat == "culture" || cat == "garden" || cat == "sports" {
							role = cat
							break
						}
					}
				}
				if role == "" {
					continue
				}
				if out.Sentence != 0 {
					return publicRelation{}, false
				}
				out = publicRelation{Sentence: n, Subject: role, Object: object, Channel: channel, Event: voice}
			}
		}
	}
	return out, out.Sentence != 0
}

// A precision-only alternative for fully matched notices. Outside this
// closed subset the previous scanner's normal section checks remain in force.
func bindNotices(text string) []publicRelation {
	var rows []publicRelation
	for len(text) > 0 {
		loc := strings.IndexAny(text, ".。")
		if loc < 0 {
			if strings.Trim(text, " \n\r") != "" {
				return nil
			}
			break
		}
		part := strings.Trim(text[:loc], " \n\r")
		if text[loc] == '.' {
			text = text[loc+1:]
		} else {
			text = text[loc+len("。"):]
		}
		if len(part) == 0 || len(part) > 384 || len(rows) >= 64 {
			return nil
		}
		row, ok := matchNotice(part, len(rows)+1)
		if !ok {
			return nil
		}
		rows = append(rows, row)
	}
	return rows
}

func (r evidence45) uncoveredSections() bool {
	return r.unbound && !r.detailBound && len(r.notices) < 2
}

// Unconfirmed predicates cannot borrow a completed act from another clause.
// This is exclusively a veto. A matching verb is never a release credential.
type releaseGap struct {
	Unit    int    `json:"unit"`
	Clause  int    `json:"clause"`
	Channel string `json:"channel"`
	Status  string `json:"status"`
}

func alternatives(v []string) *regexp.Regexp {
	if len(v) == 0 {
		panic("missing publication words")
	}
	a := make([]string, 0, len(v))
	for _, s := range v {
		if s == "" {
			panic("empty publication word")
		}
		a = append(a, regexp.QuoteMeta(s))
	}
	sort.Strings(a)
	r := regexp.MustCompile(strings.Join(a, "|"))
	r.Longest()
	return r
}

var channelWord = func() *regexp.Regexp {
	var names []string
	for s := range publicationTerms.Channel {
		names = append(names, s)
	}
	return alternatives(names)
}()
var actionWord = alternatives(publicationTerms.Action)

// Direct objects may be published to people without naming a channel.
// Hangul predicate stems indicate an act; a bare noun such as 공지사항 does
// not. This check may withhold a decision but cannot make a document public.
func unconfirmedPredicate(s string) bool {
	for {
		z := actionWord.FindStringIndex(s)
		if z == nil {
			return false
		}
		suffix := s[z[1]:]
		if suffix != "" {
			first, _ := utf8.DecodeRuneInString(suffix)
			if strings.ContainsRune("하할되될시켰해했", first) && publicationTerms.Event[s[z[0]:]] == "" {
				return true
			}
		}
		s = suffix
	}
}

// An assertion followed by a question mark is not evidence of completion,
// even when the action verb is in the past tense. Treat combined sentence
// marks and closing quotes as part of the same boundary.
func asksPublication(tail string) bool {
	for _, c := range tail {
		switch c {
		case '?', '？', '⁇', '⁈', '⁉', '❓', '❔':
			return true
		case '.', '。', '!', '！', '…', '”', '’', '"', '」', '』', ')', ']', ' ', '\uFE0F':
			continue
		default:
			if !unicode.Is(unicode.Cf, c) {
				return false
			}
		}
	}
	return false
}

func unresolvedNotice(text string, unit int) *releaseGap {
	// Use the same Hangul/width normalization as the fact scanner. Keep
	// interrogative punctuation bound to the preceding statement.
	text = norm.NFKC.String(text)
	n := 0
	scan := func(t, tail string) *releaseGap {
		if t == "" {
			return nil
		}
		n++
		if len(t) < 9 {
			return nil
		}
		s := strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				return -1
			}
			return r
		}, t)
		if asksPublication(tail) && actionWord.MatchString(removeInvisible223(s)) {
			return &releaseGap{unit, n, "unspecified", "PUBLICATION_QUESTION"}
		}
		for {
			pos := channelWord.FindStringIndex(s)
			if pos == nil {
				if unconfirmedPredicate(s) {
					return &releaseGap{unit, n, "unspecified", "UNVERIFIED_PUBLICATION_ACTION"}
				}
				return nil
			}
			if unconfirmedPredicate(s[:pos[0]]) {
				return &releaseGap{unit, n, "unspecified", "UNVERIFIED_PUBLICATION_ACTION"}
			}
			channel := publicationTerms.Channel[s[pos[0]:pos[1]]]
			s = s[pos[1]:]
			if !strings.HasPrefix(s, "에") && !strings.HasPrefix(s, "으로") && !strings.HasPrefix(s, "로") {
				continue
			}
			a := actionWord.FindStringIndex(s)
			if a == nil {
				return nil
			}
			tail := s[a[0]:]
			if publicationTerms.Event[tail] == "" {
				return &releaseGap{unit, n, channel, "UNVERIFIED_PUBLICATION_ACTION"}
			}
			return nil
		}
	}
	start := 0
	for i, r := range text {
		switch r {
		case '.', '。', '!', '?', '！', '？', '⁇', '⁈', '⁉', '❓', '❔', ';', '；', '|', '｜', '\f', '\t', '\u2029':
			if gap := scan(text[start:i], text[i:]); gap != nil {
				return gap
			}
			start = i + utf8.RuneLen(r)
		}
	}
	return scan(text[start:], "")
}

func (d *Decision) confirmPublicationScope(doc []Unit) {
	if d.Candidate != "O" && d.Disposition != "O" && !d.safeProof {
		return
	}
	for j, u := range doc {
		link, changed := notice.Analyze(u.text)
		// Nominal predicates can only be parsed within their entire closed
		// utterance. Questions, extra clauses and unmatched quotations fail.
		var gap *releaseGap
		if link.Form == "" || link.Attribute == "" || changed {
			gap = unresolvedNotice(u.text, j+1)
			if gap != nil && gap.Status == "UNVERIFIED_PUBLICATION_ACTION" && d.OpenEvidence == "civic_service" && len(doc) == 1 && !changed && !link.Unbound() && !d.openVeto && d.Candidate == "O" && d.Disposition == "REVIEW" && currentCivicUse(u.text) {
				gap = nil
			}
			// Exact one-clause completion may explain only a missing verb inflection.
			// All other gaps, cross-copy controls and downstream vetoes remain in force.
			if gap != nil && gap.Status == "UNVERIFIED_PUBLICATION_ACTION" && len(doc) == 1 &&
				!changed && !link.Unbound() && d.Disposition == "REVIEW" && d.Candidate == "O" && !d.openVeto && !d.highConcern &&
				d.contextType == "" && d.protectionPeak == "" && d.Ko != nil && d.Ko.Grade == "O" && d.Model == "O" && d.NER &&
				!d.support.PII && !d.support.Unknown && !d.support.Attachment && !d.support.Conflict && !d.support.Multi && !d.support.Weak && !d.support.Internal && !d.support.Market && !d.support.GuardC && !d.support.GuardS && notice.CompleteService(u.text) {
				gap = nil
				d.safeProof = false
				d.trialOK = false
				d.publicBasis = "기관이 공개한 이용 안내와 누구나 열람할 수 있는 대상이 한 문장에서 일치 · 실제 게시·승인 별도 확인"
				d.OpenEvidence = "service_access"
				d.Explanation = append(d.Explanation, d.publicBasis)
			}
		}
		if gap == nil {
			if clause, issue := notice.AccessGap(norm.NFKC.String(u.text)); issue != "" {
				gap = &releaseGap{j + 1, clause, "unspecified", issue}
			}
		}
		if gap == nil && notice.UnansweredDetail(u.text) {
			gap = &releaseGap{j + 1, strings.Count(u.text, ".") + strings.Count(u.text, "。") + 1, "unspecified", "UNANSWERED_DETAIL"}
		}
		if gap == nil {
			if changed {
				gap = &releaseGap{j + 1, 2, "unspecified", "PUBLICATION_SUBJECT_CHANGED"}
			} else if link.Unbound() {
				gap = &releaseGap{j + 1, link.To, link.Channel, "NOTICE_ATTRIBUTE_UNBOUND"}
			}
		}
		if gap == nil {
			continue
		}
		d.PublicationGap = gap
		d.safeProof = false
		d.trialOK = false
		d.openVeto = true
		d.OpenEvidence = ""
		if d.Candidate == "O" || d.Disposition == "O" {
			if d.Candidate == "O" {
				d.nominate("REVIEW")
			}
			d.settle("REVIEW")
			d.HoldReason = "publication_scope"
			if gap.Status == "AGGREGATE_SCOPE_UNVERIFIED" {
				d.Explanation = append(d.Explanation, "사람 단위 집계값의 모집단과 공개 범위를 확인해야 함")
			} else if gap.Status == "INDEPENDENT_VALUE_UNVERIFIED" {
				d.Explanation = append(d.Explanation, "별도 수치의 공개 범위 미확인")
			} else if gap.Status == "AUDIENCE_OBJECT_UNBOUND" {
				d.Explanation = append(d.Explanation, "열람 가능하다는 설명의 대상과 앞에서 게시한 대상 일치 미확인")
			} else if gap.Status == "NOTICE_ATTRIBUTE_UNBOUND" {
				d.Explanation = append(d.Explanation, "게시 제목과 후속 설명의 대상 일치 미확인 · 공개 범위를 별도 확인")
			} else if gap.Status == "UNANSWERED_DETAIL" {
				d.Explanation = append(d.Explanation, "공개 안내에 답이 확인되지 않은 질문이 붙어 있음 · 후속 내용 확인")
			} else if gap.Status == "PUBLICATION_SUBJECT_CHANGED" {
				d.Explanation = append(d.Explanation, "게시 주체 또는 대상이 바뀜 · 앞 문장의 공개 범위를 적용할 수 없음")
			} else {
				d.Explanation = append(d.Explanation, "일부 게시 행위의 완료 여부 미확인 · 다른 문장의 공개 사실로 대체 불가")
			}
		}
		return
	}
}
