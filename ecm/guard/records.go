package guard

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
)

// Only the types of the fields are compared. Never retain personal values.
// The grammar is closed on both ends. A comma can separate two fields of
// one record, but cannot join two subjects or two different assertions.
const IndividualRecord = "INDIVIDUAL_RECORD_FIELDS"

//go:embed record_fields.json
var recordFields []byte
var recordTypes = func() map[string]string {
	var categories map[string]string
	if err := json.Unmarshal(recordFields, &categories); err != nil {
		panic(err)
	}
	out := map[string]string{}
	for _, kind := range []string{"individual", "identity", "direct", "private"} {
		if categories[kind] == "" {
			panic("missing record category")
		}
		for _, term := range strings.Fields(categories[kind]) {
			if out[term] != "" {
				panic("ambiguous record field")
			}
			out[term] = kind
		}
	}
	return out
}()

var (
	recordPrefix = regexp.MustCompile("^(붙임|별첨|별지|첨부|부록|첨부파일|첨부자료|명부|명단|대장)(:|에는|에|은|는)")
	recordEnd    = regexp.MustCompile("([을를]((기재|기록|수록|입력|기입)(했다|하였다|했습니다|하였습니다)|(적었다|적었습니다)|((기재|기록|수록|기입|입력)한|적은)(명단|명부|목록|장부|대장|내역서|기록부)(이다|입니다)?)|[이가](기재|기록|수록|입력|기입)되어(있다|있습니다))$")
	recordSep    = regexp.MustCompile("(및|와|과|,|、|·)")
	// A qualification elsewhere can reverse a nominal attachment or describe a
	// template. Suppress positive proof but keep any protective hints.
	recordDoubt = regexp.MustCompile("예시|견본|교육용|샘플|연습용|가상|허구|모의|테스트용|빈양식|빈서식|공란|가명|익명|가림|마스킹|미첨부|삭제|제거|지웠|지운|뺐|뺀|비웠|비어있|공백처리|제외|비식별|허위|모두가렸|가렸다|가린|첨부안|오보|정정|폐기|없다|미포함|실리지않|확인되지않|불확실|철회|취소|파기|붙이지않|첨부하지않|첨부되지않|기재하지않|예정|미기재|오류|가정|아니다|않았다|[?？“”「」『』]")
)

func individualList(s string) bool {
	if len(s) < 21 || len(s) > 384 || !strings.Contains(s, "별") {
		return false
	}
	h := recordPrefix.FindStringIndex(s)
	if h == nil {
		return false
	}
	who, rest, ok := strings.Cut(s[h[1]:], "별")
	if !ok || recordTypes[who] != "individual" {
		return false
	}
	end := recordEnd.FindStringIndex(rest)
	if end == nil {
		return false
	}
	fields := rest[:end[0]]
	count := 0
	identified, confidential := false, false
	for {
		token, next := fields, ""
		for _, sep := range recordSep.FindAllStringIndex(fields, -1) {
			if recordTypes[fields[:sep[0]]] == "" {
				continue
			}
			if sep[1] == len(fields) {
				return false
			}
			token, next = fields[:sep[0]], fields[sep[1]:]
			break
		}
		count++
		if count > 6 {
			return false
		}
		switch recordTypes[token] {
		case "identity":
			identified = true
		case "direct":
			identified = true
		case "private":
			confidential = true
		default:
			return false
		}
		if next == "" {
			break
		}
		fields = next
	}
	return count >= 2 && identified && confidential
}

// A title is syntax only when the caller has parsed it separately. Keep
// any qualification inside it, even if another clause looks affirmative.
func RecordQualifier(s string) bool { return recordDoubt.MatchString(normScope(s)) }
