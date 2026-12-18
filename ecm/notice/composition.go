package notice

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Typed composition is restricted to a heading repeated verbatim as the
// publication object. All role tokens and the entire predicate must be
// consumed. No tolerance for unbound names, arbitrary suffixes, or digits
// in the object. This parser is never an authorization.
func member(set, word string) bool { return vocabulary[set][word] }

// Recognize one noun + its allowed use. Restrict suffix matching to two
// concrete categories to keep "reserved" distinct from "published".
func resourceUse(name string) (string, bool) {
	for pos := range name {
		if pos == 0 {
			continue
		}
		noun, verb := name[:pos], name[pos:]
		if member("equipment", noun) && member("equipmentAction", verb) ||
			member("premises", noun) && member("premisesAction", verb) {
			return verb, true
		}
	}
	return "", false
}
func courseBase(s string) bool {
	if member("tracks", s) {
		return true
	}
	for i := range s {
		if i > 0 && member("equipment", s[:i]) && member("tutorial", s[i:]) {
			return true
		}
	}
	return false
}
func calendarType(name, who string) string {
	if head, ok := resourceUse(name); ok && (who == name || who == head) {
		return "service"
	}
	for i := range name {
		prefix, head := name[:i], name[i:]
		if member("course", head) && courseBase(prefix) && (who == name || who == head) {
			return "course"
		}
		if !member("program", head) {
			continue
		}
		if prefix == "" && head == "주간" {
			continue
		}
		if prefix != "" && !rootPrefix(prefix, 2) && !member("tracks", prefix) {
			continue
		}
		if who == name || who == head || who == "행사" {
			return "program"
		}
	}
	return ""
}
func matchesSeries(topic string) bool {
	if member("catalogTopic", topic) {
		return true
	}
	for j := range topic {
		if j > 0 && member("catalogCycle", topic[:j]) && member("catalogTopic", topic[j:]) {
			return true
		}
	}
	return false
}

var (
	// Explicitly require a count unit and a completed schedule, never a flat
	// number with unknown semantics or a projection.
	frequency = regexp.MustCompile("^(하루|매일|매주|평일|주말|한시간)(에)?([1-9][0-9]?|한|두|세|네|다섯|여섯|일곱|여덟|아홉|열)(회|번)(씩)?(운행한다|운행합니다|다닌다|다닙니다|출발한다|출발합니다|왕복한다|왕복합니다)$")
	series    = regexp.MustCompile("^(매월|매달|매년|분기)(초|말|중순|첫째주|마지막주)(에)?(갱신한다|갱신합니다|낸다|냅니다|나온다|나옵니다|집계한다|집계합니다|발표한다|발표합니다|게시한다|게시합니다)$")
)

func composed(obj, who, value string) (string, string) {
	if utf8.RuneCountInString(obj) > 32 || utf8.RuneCountInString(who) > 32 || utf8.RuneCountInString(value) > 52 {
		return "", ""
	}
	for _, p := range []string{"해당", "이번", "위의", "같은"} {
		if rest, found := strings.CutPrefix(who, p); found {
			who = rest
			break
		}
	}
	if who == "" {
		return "", ""
	}
	for i := range obj {
		if i == 0 {
			continue
		}
		name, field := obj[:i], obj[i:]
		if member("time", field) && timeValue.MatchString(value) {
			if kind := calendarType(name, who); kind != "" {
				return kind, "time"
			}
		}
		if member("catalogMeasure", field) && (who == field || who == obj) && matchesSeries(name) && series.MatchString(value) {
			return "series", "update_cycle"
		}
		if (field == "시간표" || field == "운행시간표" || field == "운행일정") && member("transit", name) {
			if (who == name || who == "버스" && strings.HasSuffix(name, "버스")) && frequency.MatchString(value) {
				return "timetable", "frequency"
			}
			if member("vehicles", who) && transitValue.MatchString(value) {
				return "timetable", "service_time"
			}
		}
		if !member("fees", who) || strings.TrimSuffix(field, "표") != who {
			continue
		}
		if _, ok := resourceUse(name); ok {
			if kind := feeValue(value); kind != "" {
				return "public_service", kind
			}
		}
	}
	return "", ""
}

func feeValue(value string) string {
	if priceValue.MatchString(value) {
		return "tariff"
	}
	for unit := range vocabulary["units"] {
		if v, ok := strings.CutPrefix(value, unit+"단위로"); ok && (v == "받는다" || v == "받습니다" || v == "계산한다" || v == "계산합니다") {
			return "unit"
		}
	}
	return ""
}
