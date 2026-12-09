package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/helderberto/grove/internal/session"
)

var fieldOf = map[string]func(session.Session) string{
	"repo":   func(s session.Session) string { return s.Repo },
	"agent":  func(s session.Session) string { return s.Agent },
	"branch": func(s session.Session) string { return s.Branch },
	"file":   func(s session.Session) string { return strings.Join(s.Files, "\n") },
}

var ageUnits = map[byte]time.Duration{
	'm': time.Minute,
	'h': time.Hour,
	'd': 24 * time.Hour,
	'w': 7 * 24 * time.Hour,
}

type term func(session.Session) bool

func substringTerm(field func(session.Session) string, value string) term {
	return func(s session.Session) bool {
		return strings.Contains(strings.ToLower(field(s)), value)
	}
}

func parseAge(value string, now time.Time) (term, bool) {
	if len(value) < 3 || (value[0] != '<' && value[0] != '>') {
		return nil, false
	}
	unit, ok := ageUnits[value[len(value)-1]]
	n, err := strconv.Atoi(value[1 : len(value)-1])
	if !ok || err != nil || n < 0 {
		return nil, false
	}
	limit := time.Duration(n) * unit
	if value[0] == '<' {
		return func(s session.Session) bool { return now.Sub(s.LastActive) < limit }, true
	}
	return func(s session.Session) bool { return now.Sub(s.LastActive) > limit }, true
}

func parseQuery(query string, now time.Time) ([]term, []string) {
	var terms []term
	var rest []string
	for word := range strings.FieldsSeq(query) {
		name, value, ok := strings.Cut(word, ":")
		name = strings.ToLower(name)
		if ok && name == "age" {
			if t, valid := parseAge(strings.ToLower(value), now); valid {
				terms = append(terms, t)
				continue
			}
		}
		field, known := fieldOf[name]
		if !ok || !known {
			rest = append(rest, word)
			continue
		}
		if value != "" {
			terms = append(terms, substringTerm(field, strings.ToLower(value)))
		}
	}
	return terms, rest
}

func matchesTerms(s session.Session, terms []term) bool {
	for _, t := range terms {
		if !t(s) {
			return false
		}
	}
	return true
}
