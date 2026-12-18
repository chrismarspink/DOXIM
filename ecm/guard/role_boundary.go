package guard

import (
	"regexp"
	"strings"
)

// One predicate boundary policy shared by dictionary and protection passes.
// The input is compact Unicode text, so whitespace is never an identity cue.
func RoleBreak(r rune) bool {
	switch r {
	case ',', '，', '、', '|', '｜', '\n', '\r', '\t', '\f', '\u2028', '\u2029', '•':
		return true
	}
	return false
}

var predicates = regexp.MustCompile("됐고|되었고|했고|였으며|됐으며|했으며|끝났고|했는데|였는데|반면|한편|반대로")

func RoleParts(marked string) []string {
	return strings.FieldsFunc(predicates.ReplaceAllString(marked, "|"), RoleBreak)
}

// Binding is a narrow, optional veto supplied by the knowledge engine.
// It cannot supply an assessment, a grant, or a stronger classification.
type Binding func(clause, rule string) bool

func Family(rule string) int {
	switch rule {
	case "ACTIVE_DISCLOSURE_ORDER":
		return 1
	case OperationPlan, "STATE_OPERATIONAL_DETAIL":
		return 2
	case AtRiskLocation, IdentityHarm, SafetyLocation, "PROTECTED_PERSON_LOCATION":
		return 3
	case "PROCEEDING_OBSTRUCTION":
		return 4
	case AttributedScore, ConfidentialBid, "PENDING_ASSESSMENT_DETAIL":
		return 5
	case PersonalEntry, PrivateLedger, IndividualRecord, "LINKABLE_REDACTION", "RESIDUAL_PERSONAL_FIELD":
		return 6
	case "PROPRIETARY_INFORMATION":
		return 7
	case "MARKET_ADVANTAGE":
		return 8
	}
	return 0
}
