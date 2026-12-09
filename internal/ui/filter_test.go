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
