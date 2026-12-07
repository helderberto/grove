package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/helderberto/grove/internal/session"
)

func sample() []session.Session {
	return []session.Session{
		{Agent: "claude", ID: "id-1", Repo: "grove", Branch: "main", Cwd: "/w/grove", FirstPrompt: "fix parser", Status: session.StatusLive, LastActive: time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)},
		{Agent: "claude", ID: "id-2", Repo: "dotfiles", Branch: "zsh", Cwd: "/w/dotfiles", FirstPrompt: "tune prompt", Status: session.StatusLive, LastActive: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
		{Agent: "claude", ID: "id-3", Repo: "old", Branch: "main", Cwd: "/w/old", FirstPrompt: "ancient", Status: session.StatusGone, LastActive: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
}

func newModel(opts Options) Model {
	m := New(sample(), opts)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return next.(Model)
}

func press(m Model, msgs ...tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	for _, msg := range msgs {
		var next tea.Model
		next, cmd = m.Update(msg)
		m = next.(Model)
	}
	return m, cmd
}

func typed(s string) tea.Msg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestGoneHiddenByDefault(t *testing.T) {
	m := newModel(Options{})
	if len(m.items) != 2 {
		t.Errorf("items %d", len(m.items))
	}
	if m := newModel(Options{ShowGone: true}); len(m.items) != 3 {
		t.Errorf("showGone items %d", len(m.items))
	}
}

func TestCtrlAToggles(t *testing.T) {
	m, _ := press(newModel(Options{}), tea.KeyMsg{Type: tea.KeyCtrlA})
	if len(m.items) != 3 {
		t.Fatalf("on: %d", len(m.items))
	}
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyCtrlA})
	if len(m.items) != 2 {
		t.Errorf("off: %d", len(m.items))
	}
}

func TestTypingFiltersAndResetsCursor(t *testing.T) {
	m, _ := press(newModel(Options{}), tea.KeyMsg{Type: tea.KeyDown}, typed("dot"))
	if len(m.items) != 1 || m.items[0].Session.ID != "id-2" || m.cursor != 0 {
		t.Errorf("items %d cursor %d", len(m.items), m.cursor)
	}
}

func TestNavigation(t *testing.T) {
	m := newModel(Options{ShowGone: true})
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyDown}, tea.KeyMsg{Type: tea.KeyCtrlN})
	if m.cursor != 2 {
		t.Errorf("down: %d", m.cursor)
	}
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 2 {
		t.Errorf("clamp bottom: %d", m.cursor)
	}
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyUp}, tea.KeyMsg{Type: tea.KeyCtrlP})
	if m.cursor != 0 {
		t.Errorf("up: %d", m.cursor)
	}
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Errorf("clamp top: %d", m.cursor)
	}
}

func TestEnterChoosesSelected(t *testing.T) {
	m, cmd := press(newModel(Options{}), tea.KeyMsg{Type: tea.KeyDown}, tea.KeyMsg{Type: tea.KeyEnter})
	if c := m.Chosen(); c == nil || c.ID != "id-2" {
		t.Errorf("chosen %+v", c)
	}
	if !isQuit(cmd) {
		t.Error("enter should quit")
	}
}

func TestEnterWithNoMatchesDoesNothing(t *testing.T) {
	m, cmd := press(newModel(Options{}), typed("zzzzz"), tea.KeyMsg{Type: tea.KeyEnter})
	if m.Chosen() != nil || isQuit(cmd) {
		t.Error("enter on empty list must be a no-op")
	}
}

func TestQuitKeys(t *testing.T) {
	for _, k := range []tea.KeyType{tea.KeyEsc, tea.KeyCtrlC} {
		m, cmd := press(newModel(Options{}), tea.KeyMsg{Type: k})
		if m.Chosen() != nil || !isQuit(cmd) {
			t.Errorf("key %v", k)
		}
	}
}
