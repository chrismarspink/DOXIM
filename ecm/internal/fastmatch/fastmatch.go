// Package fastmatch accelerates the boolean checks used by the local rules.
// All parsing, replacements, captures, ordering and offsets belong to Go regexp.
// No document text or result is cached.
package fastmatch

import (
	"regexp"
	"regexp/syntax"
	"strings"
	"unicode/utf8"
)

type Regexp struct {
	*regexp.Regexp
	exact        bool
	alternatives []string
}

func MustCompile(pattern string) *Regexp {
	r := &Regexp{Regexp: regexp.MustCompile(pattern)}
	if len(pattern) < 12 || !utf8.ValidString(pattern) {
		return r
	}
	if !strings.ContainsAny(pattern, "\\.+*?()[]{}^$�") {
		// Every branch is an unanchored literal, including any empty one.
		if strings.Contains(pattern, "|") {
			r.alternatives = strings.Split(pattern, "|")
			r.exact = true
		}
		return r
	}
	if !strings.Contains(pattern, "|") {
		return r
	}
	parsed, e := syntax.Parse(pattern, syntax.Perl)
	if e == nil {
		if a := required(parsed); len(a) > 0 && len(a) <= 256 {
			r.alternatives = a
		}
	}
	return r
}

// Whenever node matches, at least one returned literal must be present.
// An empty list denotes no proof and the unmodified RE2 path. A capture
// or mandatory repetition inherits the proof. A union requires a proof
// for every child. One proven child is sufficient in a concatenation.
func required(n *syntax.Regexp) []string {
	switch n.Op {
	case syntax.OpLiteral:
		if n.Flags&syntax.FoldCase == 0 && len(n.Rune) > 0 {
			s := string(n.Rune)
			if !strings.ContainsRune(s, utf8.RuneError) {
				return []string{s}
			}
		}
	case syntax.OpCapture, syntax.OpPlus:
		return required(n.Sub[0])
	case syntax.OpRepeat:
		if n.Min > 0 {
			return required(n.Sub[0])
		}
	case syntax.OpConcat:
		var best []string
		for _, sub := range n.Sub {
			a := required(sub)
			if len(a) == 0 {
				continue
			}
			if len(best) == 0 || len(a) < len(best) || len(a) == len(best) && len(a[0]) > len(best[0]) {
				best = a
			}
		}
		return best
	case syntax.OpAlternate:
		var parts []string
		for _, sub := range n.Sub {
			a := required(sub)
			if len(a) == 0 || len(parts)+len(a) > 256 {
				return nil
			}
			parts = append(parts, a...)
		}
		return parts
	}
	return nil
}

func (r *Regexp) MatchString(s string) bool {
	if len(r.alternatives) > 0 {
		for _, q := range r.alternatives {
			if strings.Contains(s, q) {
				return r.exact || r.Regexp.MatchString(s)
			}
		}
		return false
	}
	return r.Regexp.MatchString(s)
}
