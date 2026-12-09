package ui

import (
	"reflect"
	"testing"

	"github.com/helderberto/grove/internal/session"
)

var fixtures = []session.Session{
	{ID: "1", Repo: "grove", Worktree: "feat-x", Branch: "main", FirstPrompt: "fix parser"},
	{ID: "2", Repo: "dotfiles", Branch: "zsh", FirstPrompt: "tune prompt"},
	{ID: "3", Repo: "grove", Branch: "release", FirstPrompt: "écrire docs"},
}

func ids(items []Item) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Session.ID)
	}
	return out
}

func TestFilterEmptyKeepsOrder(t *testing.T) {
	if got := ids(Filter(fixtures, FilterOptions{Query: ""})); !reflect.DeepEqual(got, []string{"1", "2", "3"}) {
		t.Errorf("got %v", got)
	}
}

func TestFilterRepoHighlight(t *testing.T) {
	items := Filter(fixtures, FilterOptions{Query: "gro"})
	if got := ids(items); !reflect.DeepEqual(got, []string{"1", "3"}) {
		t.Fatalf("got %v", got)
	}
	if want := []int{0, 1, 2}; !reflect.DeepEqual(items[0].Repo, want) {
		t.Errorf("repo idx %v", items[0].Repo)
	}
}

func TestFilterMatchesEachField(t *testing.T) {
	cases := map[string]string{"feat": "1", "zsh": "2", "release": "3", "tune": "2"}
	for q, want := range cases {
		items := Filter(fixtures, FilterOptions{Query: q})
		if len(items) == 0 || items[0].Session.ID != want {
			t.Errorf("%q: got %v want first %s", q, ids(items), want)
		}
	}
}

func TestFilterPromptHighlightRuneIndexes(t *testing.T) {
	items := Filter(fixtures, FilterOptions{Query: "docs"})
	if len(items) != 1 {
		t.Fatalf("got %v", ids(items))
	}
	if want := []int{7, 8, 9, 10}; !reflect.DeepEqual(items[0].Prompt, want) {
		t.Errorf("prompt idx %v want %v", items[0].Prompt, want)
	}
}

func TestFilterIgnoresSpacesAndMisses(t *testing.T) {
	if got := ids(Filter(fixtures, FilterOptions{Query: "grove main"})); !reflect.DeepEqual(got, []string{"1"}) {
		t.Errorf("got %v", got)
	}
	if got := Filter(fixtures, FilterOptions{Query: "qqqq"}); len(got) != 0 {
		t.Errorf("got %v", ids(got))
	}
}

func TestFilterMatchesLastPrompt(t *testing.T) {
	list := append([]session.Session{{ID: "4", Repo: "api", FirstPrompt: "start", LastPrompt: "rotate tokens"}}, fixtures...)
	items := Filter(list, FilterOptions{Query: "rotate"})
	if got := ids(items); !reflect.DeepEqual(got, []string{"4"}) {
		t.Fatalf("got %v", got)
	}
	if len(items[0].Prompt) != 0 {
		t.Errorf("first prompt idx %v", items[0].Prompt)
	}
}
