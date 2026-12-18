package main

import (
	"bytes"
	"compress/gzip"
	"doxim.local/ecm/guard"
	"doxim.local/ecm/kpack"
	"embed"
	"encoding/json"
	"fmt"
	"golang.org/x/text/unicode/norm"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

//go:embed knowledge.json meaning.json shared37.json impact.json
var data embed.FS

type Output struct {
	name, word string
	size       int
}
type Tree struct {
	next    map[rune]*Tree
	entries []Output
	fall    *Tree
}
type Rule struct {
	id, level, title string
	fields, roles    []string
}
type SpanHit struct {
	a, b int
	word string
}
type Subject struct {
	Name                string
	Clause              int
	Subject             [][]string
	Action, Stage, Risk []string
}
type Hint struct {
	Index   int `json:"i"`
	Support int
	Name    string
	Mixed   bool
	Missing int
	Clues   []int
}
type Agency struct {
	id         int
	name, desc string
	clauses    []int
}

var baseDiagnostic bool
var pack kpack.Receipt
var meaning struct {
	Topics       []Subject
	States, Risk map[string][]string
}
var common = map[string]Hint{}
var local []Agency
var trie Tree
var rules []Rule

func load(name string, v any) {
	graph := name == "graph.json"
	if graph {
		name += ".gz"
	}
	buf, e := data.ReadFile(name)
	check(e)
	if !kpack.Verified(name, buf) {
		panic("knowledge asset mismatch: " + name)
	}
	if graph {
		r, err := gzip.NewReader(bytes.NewReader(buf))
		check(err)
		buf, e = io.ReadAll(r)
		check(e)
		check(r.Close())
	}
	check(json.Unmarshal(bytes.TrimPrefix(buf, []byte{239, 187, 191}), v))
}
func unpack[T any](b json.RawMessage) T { var t T; check(json.Unmarshal(b, &t)); return t }
func fold(t string) string {
	var buf strings.Builder
	buf.Grow(len(t))
	for _, r := range norm.NFKC.String(t) {
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		if r >= '가' && r <= '힣' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '□' {
			buf.WriteRune(r)
		}
	}
	return buf.String()
}
func loadKnowledge() {
	if kpack.Mode(agency, baseDiagnostic) == "" {
		panic("base-only conflicts with agency")
	}
	var spec struct {
		Concepts map[string][]string
		Rules    [][]json.RawMessage
	}
	load("knowledge.json", &spec)
	if !baseDiagnostic {
		load("meaning.json", &meaning)
		var shared struct{ Accepted []Hint }
		load("shared37.json", &shared)
		for _, v := range shared.Accepted {
			if v.Index < 0 || v.Index >= len(meaning.Topics) || v.Name == "" || v.Support < 2 || meaning.Topics[v.Index].Name != v.Name || common[v.Name].Name != "" {
				panic("invalid shared topic join")
			}
			common[v.Name] = v
		}
		// Default deployments may consult only the accepted, cross-agency subset.
		// Six other topics remain caution-only in the legacy agency profile.
		selected := make([]Subject, 0, len(meaning.Topics))
		for _, topic := range meaning.Topics {
			if _, ok := common[topic.Name]; agency == "" && !ok {
				continue
			}
			if len(topic.Subject) == 0 || len(topic.Action) == 0 || topic.Clause < 1 || topic.Clause > 8 {
				panic("invalid topic")
			}
			for _, key := range topic.Stage {
				if len(meaning.States[key]) == 0 {
					panic("missing topic state")
				}
			}
			selected = append(selected, topic)
		}
		meaning.Topics = selected
		for _, topic := range meaning.Topics {
			spec.Concepts["$action"] = append(spec.Concepts["$action"], topic.Action...)
		}
	}
	spec.Concepts["$guard"] = strings.Fields("공개 배포 제공 열람 유출 전송 게시 발송 반출 공표 공유 보도 승인 결재 전결 검토 외부 대외 유지명령 시점 일부만 삭제하지않 지우지않 가리지않 판독불가 인식실패 누락되 판독실패 인식되지않 복호화실패 손상된문서 □ 방송 기자 발표 홈페이지 공시 확정 게재 올린")
	add44(spec.Concepts)
	add45(spec.Concepts)
	for key, words := range relations43 {
		spec.Concepts[key] = strings.Fields(words)
	}
	for key, words := range extraConcepts {
		spec.Concepts[key] = append(spec.Concepts[key], strings.Fields(words)...)
	}
	for key, words := range spec.Concepts {
		for _, w := range words {
			// A name ending in the same syllables as a negation is not a deletion event.
			if key == "absence" && w == "예시" {
				continue
			}
			p := &trie
			for _, ch := range fold(w) {
				if p.next == nil {
					p.next = map[rune]*Tree{}
				}
				if p.next[ch] == nil {
					p.next[ch] = &Tree{}
				}
				p = p.next[ch]
			}
			p.entries = append(p.entries, Output{key, fold(w), len([]rune(fold(w)))})
		}
	}
	linkFallbacks()
	for _, v := range spec.Rules {
		rule := Rule{unpack[string](v[0]), unpack[string](v[1]), unpack[string](v[2]), unpack[[]string](v[3]), unpack[[]string](v[4])}
		if len(rule.fields) != len(rule.roles) {
			panic("invalid rule")
		}
		for _, k := range rule.fields {
			if len(spec.Concepts[k]) == 0 {
				panic("missing concept")
			}
		}
		rules = append(rules, rule)
	}
	if agency != "" {
		loadAgency()
	}
	pack = kpack.Receipt{Mode: kpack.Mode(agency, baseDiagnostic), ID: kpack.ID(agency, baseDiagnostic), Base: len(rules), Shared: len(common), Topics: len(meaning.Topics), Local: len(local)}
	probe := pack
	probe.Units = 1
	if !probe.Valid(agency, baseDiagnostic, 1) {
		panic("unexpected knowledge counts")
	}
}
func loadAgency() {
	var g struct {
		Agencies, Targets   []string
		Units, Tasks, Items [][]json.RawMessage
	}
	load("graph.json", &g)
	for i, v := range g.Items {
		task := g.Tasks[unpack[int](v[0])]
		org := g.Agencies[unpack[int](g.Units[unpack[int](task[0])][0])]
		if org != agency {
			continue
		}
		desc := fold(g.Targets[unpack[int](v[1])])
		if len([]rune(desc)) >= 5 {
			local = append(local, Agency{i + 1, org, desc, unpack[[]int](v[2])})
		}
	}
	if len(local) == 0 {
		panic("기관명 또는 자료 확인 필요")
	}
}

type Matches map[string][]SpanHit

func (m Matches) has(keys ...string) bool {
	for _, k := range keys {
		if len(m[k]) > 0 {
			return true
		}
	}
	return false
}

// Aho–Corasick failure links are constructed once before we accept any text.
func linkFallbacks() {
	trie.fall = &trie
	q := []*Tree{}
	for _, p := range trie.next {
		p.fall = &trie
		q = append(q, p)
	}
	for i := 0; i < len(q); i++ {
		p := q[i]
		for ch, c := range p.next {
			x := p.fall
			for x != &trie && x.next[ch] == nil {
				x = x.fall
			}
			c.fall = &trie
			if y := x.next[ch]; y != nil {
				c.fall = y
			}
			c.entries = append(c.entries, c.fall.entries...)
			q = append(q, c)
		}
	}
}
func walk(v []rune, visit func(int, int, Output)) {
	p := &trie
	for i, ch := range v {
		for p != &trie && p.next[ch] == nil {
			p = p.fall
		}
		if q := p.next[ch]; q != nil {
			p = q
		}
		for _, o := range p.entries {
			visit(i+1-o.size, i+1, o)
		}
	}
}
func find(s string) Matches {
	v := []rune(s)
	out := Matches{}
	walk(v, func(i, j int, o Output) {
		if o.name == "published" && i > 0 && strings.ContainsRune("미비불", v[i-1]) && strings.HasPrefix(o.word, "공개") {
			return
		}
		out[o.name] = append(out[o.name], SpanHit{i, j, o.word})
	})
	// Preserve the original start-position tie breaker for nested expressions.
	for _, hits := range out {
		if len(hits) > 1 {
			sort.SliceStable(hits, func(i, j int) bool { return hits[i].a < hits[j].a })
		}
	}
	return out
}
func bind(m Matches, ks []string, used []SpanHit) []SpanHit {
	if len(ks) == 0 {
		return used
	}
	for _, z := range m[ks[0]] {
		unique := true
		for _, u := range used {
			if (u.a < z.b && z.a < u.b) || u.a-z.a > 68 || z.a-u.a > 68 {
				unique = false
				break
			}
		}
		if unique {
			if y := bind(m, ks[1:], append(used, z)); y != nil {
				return y
			}
		}
	}
	return nil
}
func has(s string, keys []string) bool {
	for _, w := range keys {
		if w != "" && strings.Contains(s, w) {
			return true
		}
	}
	return false
}

type Facts struct {
	knowledgeUnits                                 int
	publication                                    publicationEvidence
	localC, localS                                 bool
	criticalHint, pendingDetail                    bool
	scope                                          evidence45
	impact                                         evidence44
	flags                                          signals
	location                                       string
	memo                                           map[string]bool
	C, S, public, risk, block, uncertain, conflict bool
	why                                            []string
	seen                                           map[string]bool
}

func (f *Facts) add(id, level, note string) {
	if f.seen[id] {
		return
	}
	f.seen[id] = true
	switch level {
	case "C":
		f.C = true
	case "S":
		f.S = true
	case "O":
		f.public = true
	case "REVIEW":
		f.block = true
	}
	if len(f.why) < 24 {
		f.why = append(f.why, f.location+note)
	}
}
func (f *Facts) meaning(s, marked string, line int) {
	var parts []string
	for _, t := range meaning.Topics {
		if !has(s, t.Action) {
			continue
		}
		ok := len(t.Subject) > 0
		for _, vs := range t.Subject {
			if !has(s, vs) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		state, risk := topicEvidence(t, s)
		if state == "" && !risk {
			continue
		}
		hint, shared := common[t.Name]
		prefix := "shared:"
		if !shared {
			prefix = "supplement:"
		}
		if parts == nil {
			parts = guard.RoleParts(marked)
		}
		if !withinClause(parts, t, state, risk) {
			f.add(prefix+t.Name+":UNBOUND", "REVIEW", fmt.Sprintf("%d행 부근 · %s · 대상과 근거가 분리되거나 표현이 겹침 · 연결 확인 필요", line, t.Name))
			continue
		}
		reason := "보호 조건 추가 확인"
		level := "REVIEW"
		if shared && hint.Mixed {
			reason = "기관별 기준 충돌"
		} else if agency != "" && shared && hint.Missing == 0 && state != "" && risk && !has(s, meaning.States["예시·인용"]) && !has(s, meaning.States["부정·가림"]) {
			c, ss := false, false
			for _, n := range hint.Clues {
				if n < 5 {
					c = true
				} else {
					ss = true
				}
			}
			if c != ss {
				level = "S"
				if c {
					level = "C"
				}
				reason = "상태 및 위험 일치"
			}
		}
		f.add(prefix+t.Name+":"+level, level, fmt.Sprintf("%d행 · %s / %s / %s · 제%d호 후보", line, t.Name, state, reason, t.Clause))
	}
}

var prohibit = regexp.MustCompile("(공개|배포|제공|열람|유출|전송|게시|발송|반출|공표|공유|보도).{0,13}(금지|제한|불가|수없|하지말|허용하지않|안됨|중지|하지않|유예|보류|승인필요)|(공개|게시|발표).{0,4}된바없|(승인|결재|전결|검토)(대기|중|전|을받기전|이전)|(외부|대외).{0,12}(금지|허용하지않|제한|불가|수없)|비공개|유지명령|무단배포|부분공개|공개.{0,5}않았|발표.{0,4}예정|보도시점|보도제한|일부만|삭제하지않|지우지않|가리지않|판독불가|인식실패|누락되|판독실패|인식되지않|복호화실패|손상된문서|□")
var future = regexp.MustCompile("추후|이후|내일|다음주|내달|다음달|예정|향후|준비중|검토중|금지|초안|사전검토|미확정|미공표")
var activity = regexp.MustCompile("방송|기자|공개|발표|배포|공표|홈페이지|공시|확정|게재|보도|올린|게시")
var exempt = regexp.MustCompile("해제됐|해제되었|해제된|해제했다|해제하였|지정이만료|예시문|단순인용|위험이없|사실이없|우려가없|해당하지않|포함하지않|기재되지않|담기지않|허구의|실제가아니")
var carry = regexp.MustCompile("않았지만|지우지않|삭제하지않|가리지않|일부만|남아|남았|남긴")
var idsRE = regexp.MustCompile("(^|[^0-9])([0-9]{2}(0[1-9]|1[0-2])(0[1-9]|[12][0-9]|3[01])[- .‐‑‒–—−\\t\\r\\n]{0,3}[1-8][0-9]{6}|01[016789][- .‐‑‒–—−\\t\\r\\n]{0,3}[0-9]{3,4}[- .‐‑‒–—−\\t\\r\\n]{0,3}[0-9]{4})([^0-9]|$)")
var passport = regexp.MustCompile("(?i)(passport[ \\t]*(number|no[.]?)?|여권[ \\t]*번호)[ :=\\t-]*[a-z]{1,2}([0-9]{7,8}|[0-9]{3}[a-z][0-9]{4})([^a-z0-9]|$)")
var stamp = regexp.MustCompile("(?im)^[ \\t]*(TOP[ \\t]+SECRET|대외비|기밀)[ \\t]*\\r?$")
var hidden = regexp.MustCompile("[0-9]{6}[- .‐‑‒–—−\\t\\r\\n]{0,3}[0-9]?[＊*×xX●•]{4,7}|[0-9]{2,3}[- .‐‑‒–—−\\t\\r\\n]{0,3}[＊*×●]{3,4}[- .‐‑‒–—−\\t\\r\\n]{0,3}[0-9]{3,4}")
var email = regexp.MustCompile("[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+[.][a-zA-Z]{2,}")

func (f *Facts) scan(s string, line int, cuts []int, start int) {
	m := find(s)
	key := s
	if m.has("$action") {
		key = scopedKey(s, cuts, start)
	}
	if f.memo != nil {
		if f.memo[key] {
			return
		}
		if len(f.memo) < 4096 {
			f.memo[strings.Clone(key)] = true
		}
	}
	f.flags.collect(m, s)
	f.publication.observe(m, line)
	if len(m) == 0 && !strings.Contains(s, "비밀") && !strings.Contains(s, "대외비") {
		return
	}
	missing := m.has("absence") && !m.has("remains") && !carry.MatchString(s)
	neg := exempt.MatchString(s)
	f.flags.rel.collect(m, missing || neg || m.has("$expiry"))
	f.scope.observe(m, missing || neg || m.has("$expiry"), line)
	f.impact.scan(m, missing || neg || m.has("$expiry"), f.location, line)
	block := m.has("future") || m.has("$guard") && (prohibit.MatchString(s) || future.MatchString(s) && activity.MatchString(s))
	if block {
		f.add("hold", "REVIEW", fmt.Sprintf("%d행 · 공개 시점, 금지 또는 판독 상태 확인", line))
	}
	sensitive := m.has("criminal", "state", "threat", "protected", "privateData", "secretValue") || m.has("asset") && m.has("pending")
	if sensitive && (!missing || neg) || strings.Contains(s, "비밀") || strings.Contains(s, "대외비") {
		f.risk = true
	}
	if !missing && (m.has("evidence", "hinder", "personRisk") || m.has("property") && m.has("asset") || m.has("deliberation", "pending") && m.has("specifics")) {
		f.uncertain = true
		f.criticalHint = f.criticalHint || m.has("evidence", "hinder", "personRisk")
		f.pendingDetail = f.pendingDetail || m.has("property") && m.has("asset") || m.has("deliberation", "pending") && m.has("specifics")
	}
	for _, rule := range rules {
		if f.seen[rule.id] {
			continue
		}
		hits := bind(m, rule.fields, nil)
		if len(hits) == 0 {
			continue
		}
		if rule.level != "O" && (missing || neg) {
			if sensitive {
				f.conflict = true
			}
			continue
		}
		if rule.level == "O" && (block || future.MatchString(s)) {
			continue
		}
		terms := []string{}
		for i, h := range hits {
			terms = append(terms, rule.roles[i]+"("+h.word+")")
		}
		f.add(rule.id, rule.level, fmt.Sprintf("%d행 부근 · %s · %s", line, rule.title, strings.Join(terms, " + ")))
	}
	if m.has("$action") {
		f.meaning(s, key, line)
	}
}

var split = regexp.MustCompile("[.!?。；;]+|하지만|그러나|그런데|다만|됐지만|했지만|되었지만|했으나|되었으나|지웠으나")

func facts(text string) Facts { f := Facts{seen: map[string]bool{}}; f.read(text, ""); return f }
func (f *Facts) read(text, place string) {
	defer func() { f.knowledgeUnits++ }()
	s := removeInvisible223(norm.NFKC.String(text))
	f.scope.section(s)
	f.location = place + " "
	if !f.flags.phone && officeSpaced.MatchString(s) {
		f.flags.phone = true
	}
	// Run all detectors independently on the entire input, including the text beyond any prior match.
	for _, v := range []struct {
		rx              *regexp.Regexp
		id, grade, note string
	}{
		{stamp, "STAMP", "REVIEW", "보안 표기 발견 · 현재 유효 여부 확인"},
		{passport, "PASSPORT", "S", "여권 항목과 번호 형식 발견"},
		{idsRE, "PII", "S", "식별번호·전화 형식 확인"},
		{email, "EMAIL", "S", "이메일 형식 확인"},
		{hidden, "MASK", "REVIEW", "가림 흔적 · 다른 식별값 잔존 여부 확인"},
	} {
		if v.id == "EMAIL" && !strings.Contains(s, "@") || v.id == "MASK" && !strings.ContainsAny(s, "*xX＊×●•") || v.id == "PASSPORT" && !strings.Contains(s, "여권") && !strings.ContainsAny(s, "pP") {
			continue
		}
		pos, line := 0, 1
		for pos < len(s) {
			hit := v.rx.FindStringIndex(s[pos:])
			if hit == nil {
				break
			}
			end := pos + hit[1]
			if !f.seen[v.id] {
				line += strings.Count(s[pos:pos+hit[0]], "\n")
				f.add(v.id, v.grade, fmt.Sprintf("%d행 · %s", line, v.note))
			}
			if end <= pos {
				break
			}
			pos = end
			if v.id == "PII" && pos < len(s) && pos > 0 {
				_, n := utf8.DecodeLastRuneInString(s[:pos])
				pos -= n
			}
		}
	}
	line := 1
	for left := s; len(left) > 0; {
		ix := split.FindStringIndex(left)
		n, step := len(left), len(left)
		if ix != nil {
			n = ix[0]
			step = ix[1]
		}
		sentence := left[:n]
		x, cuts := scopedFold(sentence)
		for p := 0; p < len(x); p += 96 {
			for len(cuts) > 0 && cuts[0] <= p {
				cuts = cuts[1:]
			}
			f.scan(string(x[p:min(p+180, len(x))]), line, cuts, p)
			if p+180 >= len(x) {
				break
			}
		}
		line += strings.Count(left[:step], "\n")
		left = left[step:]
	}
	if len(local) > 0 {
		full := fold(s)
		for _, v := range local {
			if strings.Contains(full, v.desc) {
				for _, n := range v.clauses {
					if n >= 1 && n <= 4 {
						f.localC = true
					} else if n >= 5 && n <= 8 {
						f.localS = true
					}
				}
				f.add(strconv.Itoa(v.id), "REVIEW", fmt.Sprintf("%s · 기준 R%d · 근거 호 %v · 적용 범위 확인", v.name, v.id, v.clauses))
			}
		}
	}
}
