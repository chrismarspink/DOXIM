package guard

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Proof covers the common protective pass over decoded units. Its coordinates
// refer to the unit and clause, never to a compressed container. A hint can
// veto open status; it cannot certify a grade or grant a transfer.
const Schema = "local-relations/3"

type Proof struct {
	Custody      CustodyEvidence `json:"custody"`
	EntryDoubt   bool            `json:"entry_uncertain,omitempty"`
	MandateDoubt bool            `json:"mandate_uncertain,omitempty"`
	Assertion    *LocalAssertion `json:"local_assertion,omitempty"`
	ScopeDoubt   bool            `json:"assertion_scope_doubt,omitempty"`
	Exposure     Exposure        `json:"potential_exposure"`
	Schema       string          `json:"schema"`
	Clauses      int             `json:"clauses"`
	Windows      int             `json:"windows,omitempty"`
	Unbound      int             `json:"unbound_matches,omitempty"`
	Fragments    int             `json:"soft_joins,omitempty"`
	Hint         string          `json:"hint,omitempty"`
	HintUnit     int             `json:"hint_unit,omitempty"`
	HintClause   int             `json:"hint_clause,omitempty"`
	HintGrade    string          `json:"hint_grade,omitempty"`
	Bytes        int             `json:"bytes"`
	Units        int             `json:"units"`
	Rule         string          `json:"rule,omitempty"`
	Grade        string          `json:"grade,omitempty"`
	Unit         int             `json:"unit,omitempty"`
	Clause       int             `json:"clause,omitempty"`
	Matches      int             `json:"matches,omitempty"`
	HighRisk     bool            `json:"possible_c,omitempty"`
	Ambiguous    bool            `json:"ambiguous,omitempty"`
	RecordDoubt  bool            `json:"record_qualified,omitempty"`
}

func normScope(u string) string {
	return strings.Map(func(r rune) rune {
		if r >= 0xff01 && r <= 0xff5e {
			r -= 0xfee0
		}
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, u)
}
func (e *Proof) scan(s string, idx int, advisory bool, bind Binding) {
	if len(s) < 9 {
		return
	}
	if ProtectedOrder28.MatchString(s) || ProtectedPerson28.MatchString(s) || Military28.MatchString(s) || Proceeding28.MatchString(s) {
		e.HighRisk = true
	}
	g, r := Relationships(s)
	if g != "C" && !advisory {
		if ag, ar := attested(s); ag == "C" || ag == "S" && g == "" {
			g, r = ag, ar
		}
	}
	if g == "" {
		return
	}
	e.record(s, idx, advisory, bind, g, r)
}
func (e *Proof) record(s string, idx int, advisory bool, bind Binding, g, r string) {
	if !advisory && bind != nil && !bind(s, r) {
		e.Unbound++
		advisory = true
	}
	if advisory {
		if e.Hint == "" || (e.HintGrade != "C" && g == "C") {
			e.Hint = r
			e.HintGrade = g
			e.HintUnit = e.Units
			e.HintClause = idx
		}
		return
	}
	e.Matches++
	if e.Grade == "" || (e.Grade != "C" && g == "C") {
		e.Grade = g
		e.Rule = r
		e.Unit = e.Units
		e.Clause = idx
	}
}

func (e *Proof) Add(body string) { e.AddScoped(body, nil) }
func (e *Proof) AddScoped(body string, bind Binding) {
	e.Schema = Schema
	e.Units++
	e.Bytes += len(body)
	if strings.ContainsAny(body, "?？") {
		e.RecordDoubt = true
	}
	idx := 0
	var prev string
	prevIdx := 0
	clause := func(u string, soft bool) {
		idx++
		e.Clauses++
		s := u
		if len(s) == 0 {
			prev = ""
			return
		}
		if len(s) > 2048 {
			// Do not infer across arbitrary distances. Examine the entire clause in
			// overlapping UTF-8 windows but mark the association as unresolved.
			e.Ambiguous = true
			for off := 0; off < len(s); {
				end := min(off+2048, len(s))
				for end < len(s) && !utf8.RuneStart(s[end]) {
					end--
				}
				e.Windows++
				e.scan(s[off:end], idx, true, nil)
				if end == len(s) {
					break
				}
				off = end - 1024
				for !utf8.RuneStart(s[off]) {
					off--
				}
			}
			prev = ""
			return
		}
		before := e.Matches
		e.scan(s, idx, false, bind)
		// A line break can be a soft wrap. A tie spanning it is never conclusive
		// and must not connect cells, pages or separate paragraphs.
		if prev != "" && len(prev)+len(s) <= 2048 && e.Matches == before {
			e.Fragments++
			e.scan(prev+s, prevIdx, true, nil)
		}
		prev = ""
		if soft && e.Matches == before && !strings.HasSuffix(s, "다") && !strings.HasSuffix(s, "요") {
			prev = s
			prevIdx = idx
		}
	}
	// Never join separate predicates into a conclusive proof. Retain
	// co-occurrence across punctuation as a veto, as for soft line wraps.
	consume := func(s string, soft bool) {
		if !e.RecordDoubt && recordDoubt.MatchString(s) {
			e.RecordDoubt = true
		}
		if len(s) > 2048 {
			clause(s, soft)
			return
		}
		// A verified coordinated list is a single clause. Keep all ordinary
		// role boundaries unchanged for unknown, incomplete or negated syntax.
		if individualList(s) {
			idx++
			e.Clauses++
			e.record(s, idx, false, bind, "S", IndividualRecord)
			prev = ""
			return
		}
		parts := RoleParts(s)
		if len(parts) == 0 {
			clause(s, soft)
			return
		}
		if len(parts) == 1 && parts[0] == s {
			clause(s, soft)
			return
		}
		first := idx + 1
		for j, part := range parts {
			clause(part, soft && j == len(parts)-1)
		}
		// Avoid counting joins as extra units. One hint per original clause.
		if len(parts) > 1 {
			e.Fragments++
			e.scan(s, first, true, nil)
		}
	}
	// One completed statement can supply a subject to the immediately
	// following disclosure condition. Do not join cells, units or questions.
	var priorRecord string
	visit := func(raw string, stop rune) {
		begin, matches := idx, e.Matches
		s := normScope(raw)
		if len(s) > 0 {
			e.observeCustody(s)
			e.observeExposure(s)
			e.observeAssertion(raw, s, stop, begin+1, bind)
		}
		consume(s, stop == '\n' || stop == '\r')
		previous := priorRecord
		priorRecord = ""
		if (stop != '.' && stop != '。' && stop != 0) || e.RecordDoubt || e.Ambiguous || idx != begin+1 || len(raw) > 720 {
			return
		}
		if previous != "" && matches == e.Matches && disclosedIdentity(previous, s) {
			// Apply each binding veto before allowing a two-part observation.
			combined := previous + "。" + s
			if bind != nil && (!bind(previous, IdentityHarm) || !bind(s, IdentityHarm)) {
				return
			}
			e.record(combined, idx, false, bind, "C", IdentityHarm)
		}
		if len(s) <= 360 && protectedRecord.MatchString(s) {
			priorRecord = s
		}
	}
	start := 0
	for i, r := range body {
		switch r {
		case '.', '。', '!', '?', ';', '|', '\n', '\r', '\t', '\f', '；', '！', '？', '｜', '\u2028', '\u2029':
			if r == '\n' && i > 0 && body[i-1] == '\r' {
				start = i + 1
				continue
			}
			visit(body[start:i], r)
			start = i + utf8.RuneLen(r)
		}
	}
	if start < len(body) {
		visit(body[start:], 0)
	}
}

func (e *Proof) Consistent(n, units int) bool {
	if e == nil || !e.exposureConsistent() || !e.validCustody() || !e.validAssertion() || e.Schema != Schema || e.Units != units || e.Bytes != n || units < 1 || n < 1 || e.Clauses < 1 || e.Clauses > n ||
		e.Unbound < 0 || e.Unbound > e.Clauses || e.Unbound > 0 && e.Hint == "" || e.Matches < 0 || e.Matches > e.Clauses || e.Fragments < 0 || e.Fragments > e.Clauses || e.Windows < 0 || e.Ambiguous != (e.Windows > 0) {
		return false
	}
	if e.Hint != "" {
		q := Proof{Units: units, Bytes: n, Grade: e.HintGrade, Rule: e.Hint, Unit: e.HintUnit, Clause: e.HintClause, Matches: 1}
		if !q.Valid() || e.HintClause > e.Clauses || e.Fragments+e.Windows+e.Unbound == 0 {
			return false
		}
	} else if e.HintUnit != 0 || e.HintClause != 0 || e.HintGrade != "" {
		return false
	}
	if e.Matches == 0 {
		return e.Rule == "" && e.Grade == "" && e.Clause == 0 && e.Unit == 0
	}
	return e.Clause <= e.Clauses && e.Valid()
}

func (e Proof) Valid() bool {
	if e.Unit < 1 || e.Unit > e.Units || e.Clause < 1 || e.Matches < 1 || e.Bytes < 1 {
		return false
	}
	switch e.Rule {
	case IdentityHarm, SafetyLocation, OperationPlan, "ACTIVE_DISCLOSURE_ORDER", "PROTECTED_PERSON_LOCATION", "STATE_OPERATIONAL_DETAIL", "PROCEEDING_OBSTRUCTION":
		return e.Grade == "C"
	case PrivateLedger, ConfidentialBid, IndividualRecord, "PENDING_ASSESSMENT_DETAIL", "PROPRIETARY_INFORMATION", "MARKET_ADVANTAGE", "LINKABLE_REDACTION", "RESIDUAL_PERSONAL_FIELD":
		return e.Grade == "S"
	}
	return false
}
