package ui

import (
	"reflect"
	"testing"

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
		if got := ids(Filter(list, c.query)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %v want %v", c.query, got, c.want)
		}
	}
}
