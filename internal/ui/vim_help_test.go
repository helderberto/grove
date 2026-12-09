package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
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
			assert.Equal(t, c.wantOpen, m.helpOpen)
			assert.Equal(t, c.cursor, m.cursor)
			assert.Equal(t, c.query, m.input.Value())
			assert.Equal(t, c.quit, isQuit(cmd))
		})
	}
}

func TestVimHelpListsVimKeys(t *testing.T) {
	m, _ := press(vimModel(), questionMark)
	out := m.View()
	for _, want := range []string{"gg", "top", "G", "bottom", "/", "filter", "j", "k", "q", "?"} {
		assert.Contains(t, out, want)
	}
}

func TestVimFooterHelp(t *testing.T) {
	m := vimModel()
	for _, want := range []string{"? help", ", settings"} {
		assert.Contains(t, m.footer(300), want, "normal footer")
		filtering, _ := press(m, typed("i"))
		assert.NotContains(t, filtering.footer(300), want, "filter footer")
	}
}
