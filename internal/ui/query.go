package ui

import (
	"strings"

	"github.com/helderberto/grove/internal/session"
)

var fieldOf = map[string]func(session.Session) string{
	"repo":   func(s session.Session) string { return s.Repo },
	"agent":  func(s session.Session) string { return s.Agent },
	"branch": func(s session.Session) string { return s.Branch },
}

type term struct {
	field func(session.Session) string
	value string
}

func parseQuery(query string) ([]term, string) {
	var terms []term
	var rest []string
	for _, word := range strings.Fields(query) {
		name, value, ok := strings.Cut(word, ":")
		field, known := fieldOf[strings.ToLower(name)]
		if !ok || !known {
			rest = append(rest, word)
			continue
		}
		if value != "" {
			terms = append(terms, term{field, strings.ToLower(value)})
		}
	}
	return terms, strings.Join(rest, "")
}

func matchesTerms(s session.Session, terms []term) bool {
	for _, t := range terms {
		if !strings.Contains(strings.ToLower(t.field(s)), t.value) {
			return false
		}
	}
	return true
}
