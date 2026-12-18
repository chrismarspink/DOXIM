package guard

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

//go:embed common47.json
var data47 []byte

type cluster47 struct {
	Name, Subject, Value, Condition string
	Article, Support                int
	Mixed                           bool
	a, b, c                         *regexp.Regexp
}

var families47 = func() []cluster47 {
	var v struct {
		Graph, Definitions string
		Catalog            []cluster47
	}
	if json.Unmarshal(data47, &v) != nil || len(v.Catalog) == 0 || len(v.Graph) != 64 || len(v.Definitions) != 64 {
		panic("common role catalogue not loaded")
	}
	compile := func(w string) *regexp.Regexp {
		terms := strings.Fields(w)
		if len(terms) == 0 {
			panic("empty role")
		}
		for i := range terms {
			terms[i] = regexp.QuoteMeta(terms[i])
		}
		rx := regexp.MustCompile(strings.Join(terms, "|"))
		rx.Longest()
		return rx
	}
	for i := range v.Catalog {
		c := &v.Catalog[i]
		if c.Name == "" || c.Article < 5 || c.Article > 8 || c.Support < 2 {
			panic("unverified role")
		}
		c.a, c.b, c.c = compile(c.Subject), compile(c.Value), compile(c.Condition)
	}
	return v.Catalog
}()

func Candidate47(s string) bool {
	for _, c := range families47 {
		if c.a.MatchString(s) || c.b.MatchString(s) || c.c.MatchString(s) {
			return true
		}
	}
	return false
}
func apart47(x, y []int) bool { return x[1] <= y[0] || y[1] <= x[0] }
func (f cluster47) binds(s string) bool {
	if !f.a.MatchString(s) || !f.b.MatchString(s) || !f.c.MatchString(s) {
		return false
	}
	a, b, c := f.a.FindAllStringIndex(s, 12), f.b.FindAllStringIndex(s, 12), f.c.FindAllStringIndex(s, 12)
	for _, x := range a {
		for _, y := range b {
			if x[1] > y[0] || y[0]-x[1] > 72 {
				continue
			}
			for _, z := range c {
				if apart47(x, z) && apart47(y, z) && max(y[1], z[1])-min(x[0], z[0]) <= 180 {
					return true
				}
			}
		}
	}
	return false
}

var assertion47 = regexp.MustCompile("담긴|적힌|기록된|포함된|첨부된|산정하였|산정했|제출한|배정한|검토중|보관중|작성했|보고드|정리했|공유드|제출했|확인된|기재되어|명시되어|정리한|첨부합니다|보고합니다")

// A catalogue entry describes a class of risk, not a vote on this copy.
// Mixed C/S provenance is never a basis for confirming an S grade.
func Corroboration47(lines []string) string {
	reason := ""
	for i, s := range lines {
		if len(s) < 12 || len(s) > 960 {
			continue
		}
		for _, f := range families47 {
			if !f.binds(s) {
				continue
			}
			if f.Mixed {
				return ""
			}
			if !assertion47.MatchString(s) {
				continue
			}
			if reason == "" {
				reason = "COMMON_" + f.Name + "_ART" + strconv.Itoa(f.Article) + "_SEG" + strconv.Itoa(i+1)
			}
		}
	}
	return reason
}
