package ui

import (
	"reflect"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
)

func TestFilterFieldTerms(t *testing.T) {
	list := []session.Session{
		{ID: "1", Agent: "claude", Repo: "grove", Branch: "main", FirstPrompt: "fix parser"},
		{ID: "2", Agent: "codex", Repo: "grove", Branch: "feat/189-notify", FirstPrompt: "notify"},
		{ID: "3", Agent: "claude", Repo: "sandwright", Branch: "main", FirstPrompt: "fix head"},
	}
	cases := []struct {
		query string
		want  []string
	}{
		{"repo:grove", []string{"1", "2"}},
		{"repo:GRO", []string{"1", "2"}},
		{"agent:codex", []string{"2"}},
		{"branch:189", []string{"2"}},
		{"repo:grove agent:claude", []string{"1"}},
		{"repo:sand fix", []string{"3"}},
		{"repo:none", nil},
		{"repo:", []string{"1", "2", "3"}},
		{"foo:bar", nil},
	}
	for _, c := range cases {
		if got := ids(Filter(list, FilterOptions{Query: c.query})); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %v want %v", c.query, got, c.want)
		}
	}
}

func TestFilterAgeTerms(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	list := []session.Session{
		{ID: "1", Repo: "api", FirstPrompt: "rotate keys", LastActive: now.Add(-30 * time.Minute)},
		{ID: "2", Repo: "api", FirstPrompt: "rotate certs", LastActive: now.Add(-3 * time.Hour)},
		{ID: "3", Repo: "api", FirstPrompt: "rotate logs", LastActive: now.Add(-40 * 24 * time.Hour)},
		{ID: "4", Repo: "web", FirstPrompt: "rotate tokens", LastActive: now.Add(-9 * 7 * 24 * time.Hour)},
	}
	cases := []struct {
		query string
		want  []string
	}{
		{"age:<1h", []string{"1"}},
		{"age:<2H", []string{"1"}},
		{"age:<1d", []string{"1", "2"}},
		{"age:<90m", []string{"1"}},
		{"age:>30d", []string{"3", "4"}},
		{"age:>4w", []string{"3", "4"}},
		{"age:>8w", []string{"4"}},
		{"repo:api age:>30d rotate", []string{"3"}},
		{"age:<1d repo:web", nil},
		{"age:abc", nil},
		{"age:7d", nil},
		{"age:<", nil},
		{"age:<0d", nil},
		{"age:<xh", nil},
		{"age:<1y", nil},
	}
	for _, c := range cases {
		if got := ids(Filter(list, FilterOptions{Query: c.query, Now: now})); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %v want %v", c.query, got, c.want)
		}
	}
}
