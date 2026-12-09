package ui

import (
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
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
		assert.Equal(t, c.alt, hasAltScreen(ProgramOptions(c.inline)), "inline=%v", c.inline)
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
			assert.Equal(t, tt.want, m.layout())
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
		assert.Len(t, lines, c.height, out)
		assert.Contains(t, out, "╭", "height %d: list missing", c.height)
		assert.Equal(t, c.preview, strings.Contains(out, "Worktree"), "height %d: preview\n%s", c.height, out)
		for _, l := range lines {
			assert.LessOrEqual(t, len([]rune(l)), 100, "height %d", c.height)
		}
	}
}

func TestInlineFitsSmallTerminal(t *testing.T) {
	m := New(sample(), Options{Inline: true, Height: 30})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 12})
	assert.LessOrEqual(t, len(strings.Split(next.(Model).View(), "\n")), 12)
}

func TestViewClearedOnQuit(t *testing.T) {
	for _, key := range []tea.KeyType{tea.KeyEnter, tea.KeyEsc, tea.KeyCtrlC} {
		m := New(sample(), Options{Inline: true, Height: 15})
		m, _ = press(m, tea.WindowSizeMsg{Width: 100, Height: 40}, tea.KeyMsg{Type: key})
		assert.Empty(t, m.View(), "key %v", key)
	}
}
