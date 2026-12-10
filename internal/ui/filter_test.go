package ui

import (
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	assert.Equal(t, []string{"1", "2", "3"}, ids(Filter(fixtures, FilterOptions{Query: ""})))
}

func TestFilterRepoHighlight(t *testing.T) {
	items := Filter(fixtures, FilterOptions{Query: "gro"})
	require.Equal(t, []string{"1", "3"}, ids(items))
	assert.Equal(t, []int{0, 1, 2}, items[0].Repo)
}

func TestFilterMatchesEachField(t *testing.T) {
	cases := map[string]string{"feat": "1", "zsh": "2", "release": "3", "tune": "2"}
	for q, want := range cases {
		items := Filter(fixtures, FilterOptions{Query: q})
		if assert.NotEmpty(t, items, "%q", q) {
			assert.Equal(t, want, items[0].Session.ID, "%q: got %v", q, ids(items))
		}
	}
}

func TestFilterPromptHighlightRuneIndexes(t *testing.T) {
	items := Filter(fixtures, FilterOptions{Query: "docs"})
	require.Len(t, items, 1, ids(items))
	assert.Equal(t, []int{7, 8, 9, 10}, items[0].Prompt)
}

func TestFilterIgnoresSpacesAndMisses(t *testing.T) {
	assert.Equal(t, []string{"1"}, ids(Filter(fixtures, FilterOptions{Query: "grove main"})))
	assert.Empty(t, Filter(fixtures, FilterOptions{Query: "qqqq"}))
}

func TestFilterMatchesLastPrompt(t *testing.T) {
	list := append([]session.Session{{ID: "4", Repo: "api", FirstPrompt: "start", LastPrompt: "rotate tokens"}}, fixtures...)
	items := Filter(list, FilterOptions{Query: "rotate"})
	require.Equal(t, []string{"4"}, ids(items))
	assert.Empty(t, items[0].Prompt)
}

func TestFilterTranscript(t *testing.T) {
	t.Parallel()
	list := []session.Session{
		{ID: "1", Repo: "api", FirstPrompt: "start", Text: "we rotated the vault token"},
		{ID: "2", Repo: "vault", FirstPrompt: "unrelated", Text: "nothing"},
		{ID: "3", Repo: "web", FirstPrompt: "css", Text: "vault and token rotation"},
	}
	cases := []struct {
		name  string
		query string
		want  []string
	}{
		{"transcript only", "rotated", []string{"1"}},
		{"case insensitive", "ROTATED", []string{"1"}},
		{"every word must appear", "vault token", []string{"1", "3"}},
		{"words in any order", "token vault", []string{"1", "3"}},
		{"metadata ranks first", "vault", []string{"2", "1", "3"}},
		{"missing word", "vault zzz", nil},
		{"field term narrows", "repo:web vault", []string{"3"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, c.want, ids(Filter(list, FilterOptions{Query: c.query})))
		})
	}
}

func TestFilterTranscriptWords(t *testing.T) {
	t.Parallel()
	list := []session.Session{{ID: "1", Repo: "api", FirstPrompt: "start", Text: "rotate vault"}}
	items := Filter(list, FilterOptions{Query: "Vault rotate"})
	require.Len(t, items, 1)
	assert.Equal(t, []string{"vault", "rotate"}, items[0].Words)
}

func TestFilterMatchesTitle(t *testing.T) {
	t.Parallel()
	list := append([]session.Session{{ID: "5", Repo: "api", Title: "Movimentra PR", FirstPrompt: "/effort"}}, fixtures...)
	items := Filter(list, FilterOptions{Query: "movi"})
	require.Equal(t, []string{"5"}, ids(items))
	assert.Equal(t, []int{0, 1, 2, 3}, items[0].Title)
	assert.Empty(t, items[0].Prompt)
}
