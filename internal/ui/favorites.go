package ui

import (
	"maps"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/helderberto/grove/internal/session"
)

type favoritesSavedMsg struct{ err error }

func favoriteSet(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

func (m Model) favoritesFirst(list []session.Session) []session.Session {
	out := make([]session.Session, 0, len(list))
	for _, pinned := range []bool{true, false} {
		for _, s := range list {
			if m.favorites[s.ID] == pinned {
				out = append(out, s)
			}
		}
	}
	return out
}

func (m Model) toggleFavorite() (Model, tea.Cmd, bool) {
	if len(m.items) == 0 {
		return m, nil, true
	}
	id := m.items[m.cursor].Session.ID
	if m.favorites[id] {
		delete(m.favorites, id)
	} else {
		m.favorites[id] = true
	}
	m.refilter()
	m.cursor = slices.IndexFunc(m.items, func(it Item) bool { return it.Session.ID == id })
	m.scroll()
	m.resetPreview()
	if m.saveFavorites == nil {
		return m, nil, true
	}
	save, ids := m.saveFavorites, slices.Sorted(maps.Keys(m.favorites))
	return m, func() tea.Msg { return favoritesSavedMsg{err: save(ids)} }, true
}
