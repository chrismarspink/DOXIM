package notice

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed public-relations.json
var publicLexicon []byte

type Roles struct {
	Action    []string
	Operator  map[string]string
	Publisher map[string]string
	Object    map[string]string
	Channel   map[string]string
	Event     map[string]string
}

var terms = func() Roles {
	var dict Roles
	if json.Unmarshal(publicLexicon, &dict) != nil {
		panic("bad public relation dictionary")
	}
	flatten := func(groups map[string]string) map[string]string {
		out := map[string]string{}
		for category, words := range groups {
			for _, w := range strings.Fields(words) {
				if category == "" || out[w] != "" {
					panic("ambiguous public role")
				}
				out[w] = category
			}
		}
		if len(out) == 0 {
			panic("empty public role")
		}
		return out
	}
	// Store predicate roots once. Inflect completed declaratives only.
	events := map[string]string{}
	for kind, roots := range dict.Event {
		endings := []string{"했다", "하였다", "했습니다", "하였습니다"}
		switch kind {
		case "publish", "post":
		case "passive":
			endings = []string{"됐다", "되었다", "됐습니다", "되었습니다"}
		case "irregular":
			endings = []string{""}
		default:
			panic("unrecognized public event family")
		}
		for _, root := range strings.Fields(roots) {
			for _, ending := range endings {
				term := root + ending
				if events[term] != "" {
					panic("ambiguous event form")
				}
				if kind == "irregular" {
					events[term] = "post"
				} else {
					events[term] = kind
				}
			}
		}
	}
	if len(events) == 0 {
		panic("empty publication events")
	}
	return Roles{dict.Action, flatten(dict.Operator), flatten(dict.Publisher), flatten(dict.Object), flatten(dict.Channel), events}
}()

func Vocabulary() Roles { return terms }
