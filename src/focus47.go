package main

import "doxim.local/ecm/guard"

// Offline measurement only. No skipped region is credited as classified.
// Every accepted text still visits the rule, relation and privacy passes.
var focusProbe bool

func (c *Coverage) selective() bool {
	return c.Probe && c.SourceComplete && c.RulesComplete && c.Text > 4096 && c.Text <= 1<<20 && c.Units <= 1 && c.Decoded == 0 && c.OCR == 0 &&
		(c.Format == "text" || c.Format == "jsonl") && agency == "" && mode == "all" && aiMode == "full"
}

// These are reasons to ask the context classifier for help, never evidence
// that a text is safe. Keep all mentions of a typed identifier, including
// corrections and retractions, and keep uncertainty even on a single sighting.
func askContext(t, x string, p opinion) bool {
	if p.hit || p.weak || p.missing || p.unknown || !p.ner || idRx.MatchString(t) || idsRE.MatchString(t) || email.MatchString(t) || passport.MatchString(t) || hidden.MatchString(t) || stamp.MatchString(t) {
		return true
	}
	if guard.Candidate47(x) || attr.MatchString(x) || nerNeed.MatchString(x) || retract.MatchString(x) || prohibit.MatchString(x) || future.MatchString(x) {
		return true
	}
	for _, r := range factDefs {
		if r.rx.MatchString(x) {
			return true
		}
	}

	want := false
	walk([]rune(x), func(_, _ int, o Output) {
		switch o.name {
		case "personRisk", "whereabouts", "threat", "criminal", "evidence", "hinder", "state", "protected", "nationalHarm", "identity", "privateData", "pending", "deliberation", "specifics", "business", "secretValue", "asset", "property", "published", "future", "absence", "remains", "order", "restriction", "active", "$action":
			want = true
		}
	})
	return want
}
