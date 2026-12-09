package ui

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

var ctrlF = tea.KeyMsg{Type: tea.KeyCtrlF}

func listIDs(m Model) []string { return ids(m.items) }

func TestFavoritesListedFirst(t *testing.T) {
	m := newModel(Options{ShowGone: true, Favorites: []string{"id-3"}})
	if got := listIDs(m); !reflect.DeepEqual(got, []string{"id-3", "id-1", "id-2"}) {
		t.Errorf("got %v", got)
	}
}

func TestToggleFavorite(t *testing.T) {
	var saved []string
	save := func(ids []string) error { saved = ids; return nil }
	m := newModel(Options{SaveFavorites: save})
	m, cmd := press(m, tea.KeyMsg{Type: tea.KeyDown}, ctrlF)
	if got := listIDs(m); !reflect.DeepEqual(got, []string{"id-2", "id-1"}) {
		t.Fatalf("order %v", got)
	}
	if m.items[m.cursor].Session.ID != "id-2" {
		t.Errorf("cursor on %s", m.items[m.cursor].Session.ID)
	}
	if cmd == nil {
		t.Fatal("no save cmd")
	}
	if msg := cmd(); msg != (favoritesSavedMsg{}) {
		t.Errorf("msg %v", msg)
	}
	if !reflect.DeepEqual(saved, []string{"id-2"}) {
		t.Errorf("saved %v", saved)
	}
	m, cmd = press(m, ctrlF)
	cmd()
	if got := listIDs(m); !reflect.DeepEqual(got, []string{"id-1", "id-2"}) || len(saved) != 0 {
		t.Errorf("order %v saved %v", got, saved)
	}
}

func TestToggleFavoriteSaveError(t *testing.T) {
	m := newModel(Options{SaveFavorites: func([]string) error { return errors.New("disk full") }})
	m, cmd := press(m, ctrlF)
	m, _ = press(m, cmd())
	if !strings.Contains(m.notice, "disk full") {
		t.Errorf("notice %q", m.notice)
	}
}

func TestToggleFavoriteWithoutItems(t *testing.T) {
	m, cmd := press(newModel(Options{}), typed("qqqq"), ctrlF)
	if cmd != nil || len(m.favorites) != 0 {
		t.Errorf("cmd %v favorites %v", cmd, m.favorites)
	}
}

func TestRowMarksFavorite(t *testing.T) {
	m := newModel(Options{Favorites: []string{"id-1"}})
	if row := m.renderRow(m.items[0], false, 40); !strings.Contains(row, "★ grove") {
		t.Errorf("row %q", row)
	}
	if row := m.renderRow(m.items[1], false, 40); strings.Contains(row, "★") {
		t.Errorf("row %q", row)
	}
}
