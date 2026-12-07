package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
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
			if m.helpOpen != c.wantOpen {
				t.Errorf("open %v", m.helpOpen)
			}
			if q := m.input.Value(); q != c.wantQ {
				t.Errorf("query %q", q)
			}
			if isQuit(cmd) != c.wantQuit {
				t.Errorf("quit %v", isQuit(cmd))
			}
		})
	}
}

func TestHelpSwallowsKeys(t *testing.T) {
	m, _ := press(newModel(Options{}), questionMark, tea.KeyMsg{Type: tea.KeyDown}, tea.KeyMsg{Type: tea.KeyCtrlA})
	if m.cursor != 0 || m.showGone || m.Chosen() != nil {
		t.Errorf("cursor %d showGone %v", m.cursor, m.showGone)
	}
}

func TestHelpViewListsEveryBinding(t *testing.T) {
	m, _ := press(newModel(Options{}), questionMark)
	out := m.View()
	k := m.keys
	for _, b := range []key.Binding{k.Resume, k.Up, k.Down, k.ToggleGone, k.ScrollDown, k.ScrollUp, k.Quit, k.Help, k.Settings} {
		h := b.Help()
		for _, want := range []string{h.Key, h.Desc} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q\n%s", want, out)
			}
		}
	}
	for _, want := range []string{"Navigation", "Actions", "View", "╭"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q\n%s", want, out)
		}
	}
}
