package ui

import (
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func hasAltScreen(opts []tea.ProgramOption) bool {
	alt := reflect.ValueOf(tea.WithAltScreen()).Pointer()
	for _, o := range opts {
		if reflect.ValueOf(o).Pointer() == alt {
			return true
		}
	}
	return false
}

func TestProgramOptions(t *testing.T) {
	cases := []struct {
		inline bool
		alt    bool
	}{
		{false, true},
		{true, false},
	}
	for _, c := range cases {
		if got := hasAltScreen(ProgramOptions(c.inline)); got != c.alt {
			t.Errorf("inline=%v: alt screen %v", c.inline, got)
		}
	}
}

func TestInlineLayoutSizes(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		want          layout
	}{
		{"list only", 80, 15, layout{mode: listOnly, contentW: 76, listW: 76, listH: 9}},
		{"vertical", 80, 20, layout{mode: vertical, contentW: 76, listW: 76, listH: 7, previewW: 76, previewH: 6}},
		{"wide stays vertical", 200, 30, layout{mode: vertical, contentW: 196, listW: 196, listH: 12, previewW: 196, previewH: 11}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := Model{width: tt.width, height: tt.height, inline: true}
			if got := m.layout(); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func inlineView(height int) string {
	m := New(sample(), Options{Inline: true, Height: height})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	return next.(Model).View()
}

func TestInlineLayout(t *testing.T) {
	cases := []struct {
		height  int
		preview bool
	}{
		{7, false},
		{15, false},
		{19, false},
		{20, true},
		{30, true},
	}
	for _, c := range cases {
		out := inlineView(c.height)
		lines := strings.Split(out, "\n")
		if len(lines) != c.height {
			t.Errorf("height %d: got %d lines\n%s", c.height, len(lines), out)
		}
		if !strings.Contains(out, "╭") {
			t.Errorf("height %d: list missing\n%s", c.height, out)
		}
		if got := strings.Contains(out, "Worktree"); got != c.preview {
			t.Errorf("height %d: preview %v\n%s", c.height, got, out)
		}
		for _, l := range lines {
			if w := len([]rune(l)); w > 100 {
				t.Errorf("height %d: width %d", c.height, w)
			}
		}
	}
}

func TestInlineFitsSmallTerminal(t *testing.T) {
	m := New(sample(), Options{Inline: true, Height: 30})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 12})
	if n := len(strings.Split(next.(Model).View(), "\n")); n > 12 {
		t.Errorf("got %d lines", n)
	}
}

func TestViewClearedOnQuit(t *testing.T) {
	for _, key := range []tea.KeyType{tea.KeyEnter, tea.KeyEsc, tea.KeyCtrlC} {
		m := New(sample(), Options{Inline: true, Height: 15})
		m, _ = press(m, tea.WindowSizeMsg{Width: 100, Height: 40}, tea.KeyMsg{Type: key})
		if out := m.View(); out != "" {
			t.Errorf("key %v: view %q", key, out)
		}
	}
}
