package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	assert.Len(t, m.items, 2)
	assert.Len(t, newModel(Options{ShowGone: true}).items, 3)
}

func TestCtrlAToggles(t *testing.T) {
	m, _ := press(newModel(Options{}), tea.KeyMsg{Type: tea.KeyCtrlA})
	require.Len(t, m.items, 3)
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyCtrlA})
	assert.Len(t, m.items, 2)
}

func TestTypingFiltersAndResetsCursor(t *testing.T) {
	m, _ := press(newModel(Options{}), tea.KeyMsg{Type: tea.KeyDown}, typed("dot"))
	require.Len(t, m.items, 1)
	assert.Equal(t, "id-2", m.items[0].Session.ID)
	assert.Equal(t, 0, m.cursor)
}

func TestEnterChoosesSelected(t *testing.T) {
	m, cmd := press(newModel(Options{}), tea.KeyMsg{Type: tea.KeyDown}, tea.KeyMsg{Type: tea.KeyEnter})
	c := m.Chosen()
	require.NotNil(t, c)
	assert.Equal(t, "id-2", c.ID)
	assert.True(t, isQuit(cmd), "enter should quit")
}

func TestEnterWithNoMatchesDoesNothing(t *testing.T) {
	m, cmd := press(newModel(Options{}), typed("zzzzz"), tea.KeyMsg{Type: tea.KeyEnter})
	assert.Nil(t, m.Chosen(), "enter on empty list must be a no-op")
	assert.False(t, isQuit(cmd), "enter on empty list must be a no-op")
}

func TestQuitKeys(t *testing.T) {
	for _, k := range []tea.KeyType{tea.KeyEsc, tea.KeyCtrlC} {
		m, cmd := press(newModel(Options{}), tea.KeyMsg{Type: k})
		assert.Nil(t, m.Chosen(), "key %v", k)
		assert.True(t, isQuit(cmd), "key %v", k)
	}
}
