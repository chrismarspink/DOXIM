package main

import (
	"doxim.local/ecm/guard"
	"doxim.local/ecm/kpack"
	"golang.org/x/text/unicode/norm"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Keep the unsegmented text for broad protective screening. Only the
// evidence that may substantiate a shared topic must survive clause cuts.
func scopedFold(text string) ([]rune, []int) {
	var cuts []int
	out := make([]rune, 0, utf8.RuneCountInString(text))
	for _, r := range norm.NFKC.String(text) {
		if guard.RoleBreak(r) {
			if len(out) > 0 && (len(cuts) == 0 || cuts[len(cuts)-1] != len(out)) {
				cuts = append(cuts, len(out))
			}
			continue
		}
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		if r >= '가' && r <= '힣' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '□' {
			out = append(out, r)
		}
	}
	return out, cuts
}

func scopedKey(s string, cuts []int, start int) string {
	if len(cuts) == 0 {
		return s
	}
	r := []rune(s)
	var b strings.Builder
	pos := 0
	for _, i := range cuts {
		n := i - start
		if n >= len(r) {
			break
		}
		if n <= pos {
			continue
		}
		b.WriteString(string(r[pos:n]))
		b.WriteByte('|')
		pos = n
	}
	if pos == 0 {
		return s
	}
	b.WriteString(string(r[pos:]))
	return b.String()
}

// For each subset of roles retain the earliest possible end. A single span
// cannot prove two roles. No recursive search over combinations of hits.
func distinctRoles(s string, roles [][]string) bool {
	if len(roles) < 2 || len(roles) > 5 {
		return false
	}
	var end [32]int
	limit := 1 << len(roles)
	for i := 1; i < limit; i++ {
		end[i] = len(s) + 1
	}
	for mask := 0; mask < limit-1; mask++ {
		off := end[mask]
		if off >= len(s) {
			continue
		}
		for j, terms := range roles {
			next := mask | (1 << j)
			if next == mask || end[next] <= off {
				continue
			}
			for _, w := range terms {
				if w == "" {
					continue
				}
				if i := strings.Index(s[off:], w); i >= 0 {
					end[next] = min(end[next], off+i+len(w))
				}
			}
		}
	}
	return end[limit-1] <= len(s)
}

func withinClause(parts []string, t Subject, state string, risk bool) bool {
	roles := make([][]string, 0, 5)
	roles = append(roles, t.Subject...)
	roles = append(roles, t.Action)
	if state != "" {
		roles = append(roles, meaning.States[state])
	}
	if risk {
		hazards := meaning.Risk[strconv.Itoa(t.Clause)]
		if len(t.Risk) != 0 {
			hazards = append(append([]string{}, hazards...), t.Risk...)
		}
		roles = append(roles, hazards)
	}
	for _, p := range parts {
		if distinctRoles(p, roles) {
			return true
		}
	}
	return false
}

// An action caught in a disputed binding may support a second-pass rule
// only when its own local subject and context also survive the split.
// Unrelated families and independent clauses keep their own evidence.
func relationVeto(receipt *kpack.Receipt) guard.Binding {
	if receipt == nil || len(receipt.Findings) == 0 {
		return nil
	}
	var disputed []Subject
	for _, id := range receipt.Findings {
		if !strings.HasSuffix(id, ":UNBOUND") {
			continue
		}
		for _, t := range meaning.Topics {
			if strings.HasSuffix(id, ":"+t.Name+":UNBOUND") {
				disputed = append(disputed, t)
			}
		}
	}
	if len(disputed) == 0 {
		return nil
	}
	return func(s, rule string) bool {
		family := guard.Family(rule)
		text := fold(s)
		for _, t := range disputed {
			if t.Clause != family || !has(text, t.Action) {
				continue
			}
			state, risk := topicEvidence(t, text)
			if state == "" && !risk || !withinClause([]string{text}, t, state, risk) {
				return false
			}
		}
		return true
	}
}
func topicEvidence(t Subject, s string) (string, bool) {
	state := ""
	for _, k := range t.Stage {
		if has(s, meaning.States[k]) {
			state = k
			break
		}
	}
	return state, has(s, t.Risk) || has(s, meaning.Risk[strconv.Itoa(t.Clause)])
}
