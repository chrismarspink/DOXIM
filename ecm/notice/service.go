package notice

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"sort"
	"strings"
)

//go:embed service.json
var serviceSpec []byte

type serviceOntology struct {
	Topic map[string]string
	Edges map[string][]string
}

var serviceRules = func() serviceOntology {
	var s serviceOntology
	if json.Unmarshal(serviceSpec, &s) != nil {
		panic("service vocabulary")
	}
	return s
}()

func slot(k string) string {
	words := strings.Fields(serviceRules.Topic[k])
	if len(words) == 0 {
		panic(k)
	}
	sort.SliceStable(words, func(i, j int) bool { return len(words[i]) > len(words[j]) })
	for i, w := range words {
		words[i] = regexp.QuoteMeta(w)
	}
	return "(?:" + strings.Join(words, "|") + ")"
}

var (
	audience         = "(?:" + slot("audience") + "(?:대상|용)?)?"
	serviceTitle     = regexp.MustCompile("^" + audience + "(" + slot("benefits") + "|" + slot("services") + "|" + slot("procedure") + ")(" + slot("action") + ")?(" + slot("property") + ")?(" + slot("form") + ")?$")
	mediaPrinted     = regexp.MustCompile("^(?:(?:민원실|안내창구|신청창구|현장)에(?:비치한|놓인))?" + slot("print") + "(?:으로|로)(공개|공표|게시|배포|게재)(?:했|하였)(?:다|습니다)$")
	namedChannel     = regexp.MustCompile("^(?:" + slot("place") + ")?(누리집|공식누리집|홈페이지|게시판|공식홈페이지|안내판|웹사이트|공지게시판|소식지)에(.*)$")
	direction        = "(?:(?:" + slot("person") + "(?:은|는|이|가)|" + slot("object") + "(?:할때|할경우|시|할때에는|때|하려면|하려는사람은|하려는분은)))?"
	docs             = slot("doc") + "(?:(?:와|과|및|하고|,|·)" + slot("doc") + "){0,3}"
	method           = slot("method") + "(?:(?:과|와|또는|이나|나|및)" + slot("method") + ")?"
	duePeriod        = "(?:" + slot("month") + "|" + month + ")(?:한달|한달간|내내|중|말까지|까지|한달동안|부터(?:" + slot("month") + "|" + month + ")까지)?"
	quantity         = "(?:" + slot("duration") + "|[1-9][0-9]?(?:일|주|개월|시간))"
	feeUnit          = "(?:" + slot("unit") + "(?:당|마다|별로)|1(?:장|건|부|쪽|인)당)"
	serviceRelations = []struct {
		role    string
		matcher *regexp.Regexp
	}{
		{"document_requirement", regexp.MustCompile("^" + direction + docs + "(?:만|을|를)?(?:(?:창구에|현장에서|신청서에|신청시에|방문시|함께|직접|온라인으로|우편으로|접수처에|기한안에|신청시|방문할때)){0,2}(?:(?:제출|첨부|지참|준비|제시|구비)(?:하세요|해주세요|하여주세요|해야한다|해야합니다|해주시기바랍니다|하시기바랍니다|하면된다|하면됩니다|할것|하십시오)|(?:내|보여주|가져오|갖추)면(?:된다|됩니다)|내야(?:한다|합니다)|가져오세요)$")},
		{"document_requirement", regexp.MustCompile("^(?:필요한서류|구비서류|준비물|제출서류|지참물)(?:은|는|:|：)" + docs + "(?:이다|입니다|다|랍니다)?$")},
		{"window", regexp.MustCompile("^" + slot("due") + "(?:은|는|:|：)" + duePeriod + "(?:(?:이다|입니다|다|받는다|받습니다|진행된다|진행됩니다|로한다|로합니다))?$")},
		{"route", regexp.MustCompile("^" + slot("object") + "(?:은|는)" + method + "(?:에서|로|으로|을통해|를통해|으로도|만으로)(?:가능하다|가능합니다|받는다|받습니다|할수있다|할수있습니다|하면된다|하면됩니다)$")},
		{"duration", regexp.MustCompile("^" + slot("object") + "(?:한날부터|한뒤|한후|후|일부터|한날로부터|뒤|시점부터)" + quantity + "(?:안에|이내에|이내|내에|내)(?:처리|결정|회신|발급|통지|통보|답변|결과를통보|처리결과를통지|공개여부를결정)(?:한다|합니다|된다|됩니다|할수있다|할수있습니다)$")},
		{"duration", regexp.MustCompile("^(?:처리|결정|발급|회신)(?:기한|기간|소요기간)(?:은|는|:|：)" + quantity + "(?:이내|정도)?(?:이다|입니다|다|이걸린다|이소요된다)?$")},
		{"fee", regexp.MustCompile("^" + slot("charge") + "(?:은|는|:|：)(?:(?:무료|없음|없다|없습니다|별도없음|면제|(?:" + feeUnit + ")?[1-9][0-9]{0,4}원)(?:이다|입니다|다|을받는다|을받습니다|이부과된다|이부과됩니다)?|" + feeUnit + "(?:으로|로)?(?:받는다|받습니다|계산한다|계산합니다|부과한다|부과합니다))$")},
	}
)

func groupHas(k, s string) bool {
	if s == "" {
		return false
	}
	for _, v := range strings.Fields(serviceRules.Topic[k]) {
		if v == s {
			return true
		}
	}
	return false
}
func validEdge(key, role string) bool {
	for _, r := range serviceRules.Edges[key] {
		if role == r {
			return true
		}
	}
	return false
}
func topicClass(obj string) string {
	m := serviceTitle.FindStringSubmatch(obj)
	if m == nil || (m[3] == "" && m[4] == "") {
		return ""
	}
	switch {
	case m[2] == "신청" || m[2] == "접수" || m[2] == "모집" || m[2] == "참여" || m[2] == "참가" || m[2] == "수강신청" || m[4] == "모집안내" || m[4] == "신청안내":
		return "application"
	case groupHas("procedure", m[1]) || m[3] == "처리절차" || m[3] == "절차" || m[3] == "구비서류" || m[3] == "제출서류":
		return "process"
	case m[2] != "" || m[4] == "이용안내":
		return "service"
	}
	return ""
}

// Completed public act, no implicit grant. A publisher can be absent from
// the text; use a reported, unspecified source rather than invent an actor.
func serviceAnchor(s string) Link {
	who, rest := source(s)
	if who == "" {
		rest = s
		who = "unspecified"
	}
	for i, r := range rest {
		if i == 0 || r != '을' && r != '를' {
			continue
		}
		category := topicClass(rest[:i])
		if category == "" {
			continue
		}
		tail := rest[i+len("을"):]
		var medium, verb string
		if m := namedChannel.FindStringSubmatch(tail); m != nil {
			medium, verb = terms.Channel[m[1]], terms.Event[m[2]]
		} else if mediaPrinted.MatchString(tail) {
			medium, verb = "notice", "publish"
		} else {
			medium, verb = event(tail)
		}
		if medium != "" && (verb == "publish" || verb == "post") {
			return Link{Form: "service", Publisher: who, Object: category, Channel: medium, Action: verb}
		}
	}
	return Link{}
}
func roleOf(s string) string {
	for _, e := range serviceRelations {
		if e.matcher.MatchString(s) {
			return e.role
		}
	}
	return ""
}

// Accept one or two different service instructions. Conjoined instructions
// must each have their own typed relation to the single service, without
// inferring a missing field from the preceding clause.
func serviceDetail(category, s string) string {
	if k := roleOf(s); validEdge(category, k) {
		return k
	}
	for _, end := range []struct{ tail, final string }{{"이고", "이다"}, {"이며", "이다"}, {"이며,", "이다"}, {"하고", "한다"}, {"하고,", "한다"}, {"하며", "한다"}, {"이며", "입니다"}} {
		a, b, ok := strings.Cut(s, end.tail)
		if !ok || a == "" || b == "" {
			continue
		}
		l, r := roleOf(a+end.final), roleOf(b)
		if l != r && validEdge(category, l) && validEdge(category, r) {
			return l + "+" + r
		}
	}
	return ""
}
func serviceClaim(raw string) Link {
	if len(raw) > 4096 || !strings.ContainsAny(raw, ".。") || strings.ContainsAny(raw, "\t\n\r\f;；|｜!?！？「」") {
		return Link{}
	}
	normalized := strings.TrimSuffix(strings.ReplaceAll(strings.ReplaceAll(raw, " ", ""), "。", "."), ".")
	a, b, ok := strings.Cut(normalized, ".")
	if !ok || b == "" || strings.Contains(b, ".") {
		return Link{}
	}
	l := serviceAnchor(a)
	if l.Object == "" {
		return Link{}
	}
	if key := serviceDetail(l.Object, b); key != "" {
		l.Attribute = key
		l.From = 1
		l.To = 2
		return l
	}
	return Link{}
}

// A title can vouch for a completed action, not an unanswered question
// that comes after it. An explicit later answer is not a trailing question.
func UnansweredDetail(raw string) bool {
	if !strings.ContainsAny(raw, "?？⁇⁈⁉❓❔") {
		return false
	}
	s := strings.TrimRight(raw, " \r\n\t.!。！…“”’\"'」』)]\ufe0f")
	i := strings.LastIndexAny(s, "?？⁇⁈⁉❓❔")
	if i < 0 {
		return false
	}
	for _, r := range s[i:] {
		if !strings.ContainsRune("?？⁇⁈⁉❓❔\ufe0f", r) {
			return false
		}
	}
	prefix := s[:i]
	j := strings.LastIndexAny(prefix, ".。!\r\n！")
	if j <= 0 || !completed.MatchString(prefix[:j]) {
		return false
	}
	return true
}

// The entire document, not a substring, must parse as a public service
// instruction. This is a typed noun (a required document), not a claim
// about authority or evidence of successful submission.
func RequiresDocument(raw string) bool {
	if len(raw) > 4096 || !strings.ContainsAny(raw, ".。") {
		return false
	}
	l := serviceClaim(raw)
	return l.Form == "service" && strings.Contains(l.Attribute, "document_requirement") && !ownerChanged(raw)
}

// Only a completed release by an explicit publisher on a known channel
// can describe a service. The noun and its administrative attribute must
// both be consumed. Blank or partly filled forms are out of scope here.
var describedService = regexp.MustCompile("^" + audience + "(" + slot("services") + "|" + slot("benefits") + "|" + slot("procedure") + ")(" + slot("action") + ")?(" + slot("property") + ")$")

func ServiceObject(s string) bool { return len(s) <= 180 && describedService.MatchString(s) }
