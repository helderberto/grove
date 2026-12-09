package ui

import (
	"testing"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

var questionMark = typed("?")

func TestHelpToggle(t *testing.T) {
	cases := []struct {
		name     string
		msgs     []tea.Msg
		wantOpen bool
		wantQ    string
		wantQuit bool
	}{
		{"opens on ?", []tea.Msg{questionMark}, true, "", false},
		{"closes on ?", []tea.Msg{questionMark, questionMark}, false, "", false},
		{"closes on esc without quitting", []tea.Msg{questionMark, tea.KeyMsg{Type: tea.KeyEsc}}, false, "", false},
		{"swallows typing", []tea.Msg{questionMark, typed("dot")}, true, "", false},
		{"swallows enter", []tea.Msg{questionMark, tea.KeyMsg{Type: tea.KeyEnter}}, true, "", false},
		{"ctrl+c quits", []tea.Msg{questionMark, tea.KeyMsg{Type: tea.KeyCtrlC}}, true, "", true},
		{"typed into non-empty query", []tea.Msg{typed("a"), questionMark}, false, "a?", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, cmd := press(newModel(Options{}), c.msgs...)
			assert.Equal(t, c.wantOpen, m.helpOpen)
			assert.Equal(t, c.wantQ, m.input.Value())
			assert.Equal(t, c.wantQuit, isQuit(cmd))
		})
	}
}

func TestHelpSwallowsKeys(t *testing.T) {
	m, _ := press(newModel(Options{}), questionMark, tea.KeyMsg{Type: tea.KeyDown}, tea.KeyMsg{Type: tea.KeyCtrlA})
	assert.Equal(t, 0, m.cursor)
	assert.False(t, m.showGone)
	assert.Nil(t, m.Chosen())
}

func TestHelpViewListsEveryBinding(t *testing.T) {
	m, _ := press(newModel(Options{}), questionMark)
	out := m.View()
	k := m.keys
	for _, b := range []key.Binding{k.Resume, k.Up, k.Down, k.ToggleGone, k.ScrollDown, k.ScrollUp, k.Quit, k.Help, k.Settings} {
		h := b.Help()
		for _, want := range []string{h.Key, h.Desc} {
			assert.Contains(t, out, want)
		}
	}
	for _, want := range []string{"Navigation", "Actions", "View", "╭"} {
		assert.Contains(t, out, want)
	}
}
