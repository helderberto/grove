package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func vimModel() Model {
	list := sample()
	for i := range list {
		list[i].LastPrompt = strings.Repeat("later words ", 60)
	}
	m, _ := press(New(list, Options{ShowGone: true, Keymap: "vim"}), tea.WindowSizeMsg{Width: 120, Height: 30})
	return m
}

var (
	esc   = tea.KeyMsg{Type: tea.KeyEsc}
	enter = tea.KeyMsg{Type: tea.KeyEnter}
)

func TestVimModes(t *testing.T) {
	cases := []struct {
		name      string
		keys      []tea.Msg
		cursor    int
		filtering bool
		query     string
		quit      bool
	}{
		{"starts in normal", nil, 0, false, "", false},
		{"j moves down", []tea.Msg{typed("j"), typed("j")}, 2, false, "", false},
		{"k moves up", []tea.Msg{typed("j"), typed("j"), typed("k")}, 1, false, "", false},
		{"arrows move", []tea.Msg{tea.KeyMsg{Type: tea.KeyDown}}, 1, false, "", false},
		{"G jumps to bottom", []tea.Msg{typed("G")}, 2, false, "", false},
		{"gg jumps to top", []tea.Msg{typed("G"), typed("g"), typed("g")}, 0, false, "", false},
		{"single g does nothing", []tea.Msg{typed("G"), typed("g")}, 2, false, "", false},
		{"g then other key cancels gg", []tea.Msg{typed("G"), typed("g"), typed("k"), typed("g")}, 1, false, "", false},
		{"letters do not filter", []tea.Msg{typed("x")}, 0, false, "", false},
		{"slash enters filter", []tea.Msg{typed("/")}, 0, true, "", false},
		{"i enters filter", []tea.Msg{typed("i")}, 0, true, "", false},
		{"q quits", []tea.Msg{typed("q")}, 0, false, "", true},
		{"esc quits", []tea.Msg{esc}, 0, false, "", true},
		{"ctrl-c quits", []tea.Msg{tea.KeyMsg{Type: tea.KeyCtrlC}}, 0, false, "", true},
		{"filter mode types query", []tea.Msg{typed("i"), typed("jkqg")}, 0, true, "jkqg", false},
		{"esc returns to normal keeping query", []tea.Msg{typed("/"), typed("o"), esc}, 0, false, "o", false},
		{"j after esc moves", []tea.Msg{typed("/"), typed("o"), esc, typed("j")}, 1, false, "o", false},
		{"filter mode arrows move", []tea.Msg{typed("i"), tea.KeyMsg{Type: tea.KeyDown}}, 1, true, "", false},
		{"ctrl-c quits from filter", []tea.Msg{typed("i"), tea.KeyMsg{Type: tea.KeyCtrlC}}, 0, true, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, cmd := press(vimModel(), c.keys...)
			if m.cursor != c.cursor {
				t.Errorf("cursor %d want %d", m.cursor, c.cursor)
			}
			if m.filtering != c.filtering {
				t.Errorf("filtering %v", m.filtering)
			}
			if m.input.Value() != c.query {
				t.Errorf("query %q want %q", m.input.Value(), c.query)
			}
			if isQuit(cmd) != c.quit {
				t.Errorf("quit %v", isQuit(cmd))
			}
		})
	}
}

func TestVimEnterResumes(t *testing.T) {
	cases := []struct {
		name string
		keys []tea.Msg
		want string
	}{
		{"normal", []tea.Msg{typed("j"), enter}, "id-2"},
		{"filter", []tea.Msg{typed("/"), typed("ancient"), enter}, "id-3"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, cmd := press(vimModel(), c.keys...)
			if ch := m.Chosen(); ch == nil || ch.ID != c.want || !isQuit(cmd) {
				t.Errorf("chosen %+v quit %v", ch, isQuit(cmd))
			}
		})
	}
}

func TestVimHalfPage(t *testing.T) {
	m, _ := press(vimModel(), tea.KeyMsg{Type: tea.KeyCtrlD})
	if m.preview.YOffset == 0 {
		t.Error("ctrl-d should scroll down")
	}
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyCtrlU})
	if m.preview.YOffset != 0 {
		t.Errorf("ctrl-u offset %d", m.preview.YOffset)
	}
}

func TestVimModeInPromptLine(t *testing.T) {
	cases := []struct {
		name    string
		keys    []tea.Msg
		want    string
		notWant string
	}{
		{"normal", nil, "NORMAL", "FILTER"},
		{"filter", []tea.Msg{typed("i")}, "FILTER", "NORMAL"},
		{"back to normal", []tea.Msg{typed("i"), esc}, "NORMAL", "FILTER"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, _ := press(vimModel(), c.keys...)
			line := m.promptLine(80)
			if !strings.Contains(line, c.want) || strings.Contains(line, c.notWant) {
				t.Errorf("prompt %q", line)
			}
		})
	}
}

func TestDefaultPromptHasNoMode(t *testing.T) {
	line := newModel(Options{}).promptLine(80)
	if strings.Contains(line, "NORMAL") || strings.Contains(line, "FILTER") {
		t.Errorf("prompt %q", line)
	}
}

func TestVimFooter(t *testing.T) {
	cases := []struct {
		name    string
		keys    []tea.Msg
		want    []string
		notWant []string
	}{
		{"normal", nil, []string{"⏎ resume", "j down", "k up", "gg top", "G bottom", "/ filter", "q quit"}, []string{"esc normal"}},
		{"filter", []tea.Msg{typed("i")}, []string{"⏎ resume", "↑ up", "↓ down", "esc normal"}, []string{"q quit", "/ filter"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, _ := press(vimModel(), c.keys...)
			out := m.footer(300)
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("missing %q in %q", w, out)
				}
			}
			for _, w := range c.notWant {
				if strings.Contains(out, w) {
					t.Errorf("unexpected %q in %q", w, out)
				}
			}
		})
	}
}
