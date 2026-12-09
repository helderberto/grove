package ui

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ctrlF = tea.KeyMsg{Type: tea.KeyCtrlF}

func listIDs(m Model) []string { return ids(m.items) }

func TestFavoritesListedFirst(t *testing.T) {
	m := newModel(Options{ShowGone: true, Favorites: []string{"id-3"}})
	assert.Equal(t, []string{"id-3", "id-1", "id-2"}, listIDs(m))
}

func TestToggleFavorite(t *testing.T) {
	var saved []string
	save := func(ids []string) error { saved = ids; return nil }
	m := newModel(Options{SaveFavorites: save})
	m, cmd := press(m, tea.KeyMsg{Type: tea.KeyDown}, ctrlF)
	require.Equal(t, []string{"id-2", "id-1"}, listIDs(m))
	assert.Equal(t, "id-2", m.items[m.cursor].Session.ID)
	require.NotNil(t, cmd, "no save cmd")
	assert.Equal(t, favoritesSavedMsg{}, cmd())
	assert.Equal(t, []string{"id-2"}, saved)
	m, cmd = press(m, ctrlF)
	cmd()
	assert.Equal(t, []string{"id-1", "id-2"}, listIDs(m))
	assert.Empty(t, saved)
}

func TestToggleFavoriteSaveError(t *testing.T) {
	m := newModel(Options{SaveFavorites: func([]string) error { return errors.New("disk full") }})
	m, cmd := press(m, ctrlF)
	m, _ = press(m, cmd())
	assert.Contains(t, m.notice, "disk full")
}

func TestToggleFavoriteWithoutItems(t *testing.T) {
	m, cmd := press(newModel(Options{}), typed("qqqq"), ctrlF)
	assert.Nil(t, cmd)
	assert.Empty(t, m.favorites)
}

func TestRowMarksFavorite(t *testing.T) {
	m := newModel(Options{Favorites: []string{"id-1"}})
	assert.Contains(t, m.renderRow(m.items[0], false, 40), "★ grove")
	assert.NotContains(t, m.renderRow(m.items[1], false, 40), "★")
}
