package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestVimHelp(t *testing.T) {
	cases := []struct {
		name     string
		msgs     []tea.Msg
		wantOpen bool
		cursor   int
		query    string
		quit     bool
	}{
		{"? opens in normal", []tea.Msg{questionMark}, true, 0, "", false},
		{"? opens with query", []tea.Msg{typed("/"), typed("o"), esc, questionMark}, true, 0, "o", false},
		{"? closes", []tea.Msg{questionMark, questionMark}, false, 0, "", false},
		{"esc closes without quitting", []tea.Msg{questionMark, esc}, false, 0, "", false},
		{"swallows j", []tea.Msg{questionMark, typed("j")}, true, 0, "", false},
		{"swallows q", []tea.Msg{questionMark, typed("q")}, true, 0, "", false},
		{"ctrl-c quits", []tea.Msg{questionMark, tea.KeyMsg{Type: tea.KeyCtrlC}}, true, 0, "", true},
		{"? types in filter mode", []tea.Msg{typed("i"), questionMark}, false, 0, "?", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, cmd := press(vimModel(), c.msgs...)
			if m.helpOpen != c.wantOpen {
				t.Errorf("open %v", m.helpOpen)
			}
			if m.cursor != c.cursor {
				t.Errorf("cursor %d", m.cursor)
			}
			if q := m.input.Value(); q != c.query {
				t.Errorf("query %q", q)
			}
			if isQuit(cmd) != c.quit {
				t.Errorf("quit %v", isQuit(cmd))
			}
		})
	}
}

func TestVimHelpListsVimKeys(t *testing.T) {
	m, _ := press(vimModel(), questionMark)
	out := m.View()
	for _, want := range []string{"gg", "top", "G", "bottom", "/", "filter", "j", "k", "q", "?"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q\n%s", want, out)
		}
	}
}

func TestVimFooterHelp(t *testing.T) {
	m := vimModel()
	for _, want := range []string{"? help", ", settings"} {
		if out := m.footer(300); !strings.Contains(out, want) {
			t.Errorf("normal footer %q", out)
		}
		if out, _ := press(m, typed("i")); strings.Contains(out.footer(300), want) {
			t.Errorf("filter footer %q", out.footer(300))
		}
	}
}
