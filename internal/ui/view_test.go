package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
)

func TestViewRenders(t *testing.T) {
	m := newModel(Options{Now: func() time.Time { return time.Date(2026, 1, 3, 3, 0, 0, 0, time.UTC) }})
	out := m.View()
	for _, want := range []string{"╭", "╯", "> ", "2/2", "grove", "dotfiles", "3h", "●", "Repo", "Branch", "Path", "Agent", "Session", "Last active", "First prompt", "Last prompt", "fix parser", "id-1", "ctrl+d", "ctrl+u"} {
		assert.Contains(t, out, want)
	}
	assert.NotContains(t, out, "ancient", "gone session must be hidden")
}

func TestViewUsesTheme(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	cases := []struct {
		name  string
		theme Theme
		want  Theme
	}{
		{"default", Theme{}, Branch},
		{"branch", Branch, Branch},
		{"nord", nordTheme(t), nordTheme(t)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := termenv.TrueColor.Color(string(c.want.Accent)).Sequence(false)
			out := newModel(Options{Theme: c.theme}).View()
			assert.Contains(t, out, want, "accent missing")
		})
	}
}

func TestViewMatchCountAfterFilter(t *testing.T) {
	m, _ := press(newModel(Options{ShowGone: true}), typed("old"))
	out := m.View()
	assert.Contains(t, out, "1/3")
	assert.Contains(t, out, "ancient")
}

func TestViewEmptyResults(t *testing.T) {
	m, _ := press(newModel(Options{}), typed("zzzzz"))
	out := m.View()
	assert.Contains(t, out, "0/2")
	assert.Contains(t, out, "no matches")
}

func TestViewBeforeSizeIsEmpty(t *testing.T) {
	assert.Empty(t, New(sample(), Options{}).View())
}

func TestViewFitsWindow(t *testing.T) {
	m := New(sample(), Options{})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 60, Height: 14})
	out := next.(Model).View()
	lines := strings.Split(out, "\n")
	assert.LessOrEqual(t, len(lines), 14)
	for _, l := range lines {
		assert.LessOrEqual(t, len([]rune(l)), 60, l)
	}
}

func sized(w, h int) Model {
	next, _ := New(sample(), Options{}).Update(tea.WindowSizeMsg{Width: w, Height: h})
	return next.(Model)
}

func TestViewPreviewByLayout(t *testing.T) {
	tests := []struct {
		w, h int
		want bool
	}{
		{80, 15, false},
		{80, 30, true},
		{120, 40, true},
	}
	for _, tt := range tests {
		out := sized(tt.w, tt.h).View()
		assert.Equal(t, tt.want, strings.Contains(out, "Last active"), "%dx%d preview\n%s", tt.w, tt.h, out)
	}
}

func TestViewLinesWithinWidth(t *testing.T) {
	for _, w := range []int{60, 80, 120} {
		for _, h := range []int{15, 30, 40} {
			lines := strings.Split(sized(w, h).View(), "\n")
			assert.LessOrEqual(t, len(lines), h, "%dx%d height", w, h)
			for _, l := range lines {
				assert.LessOrEqual(t, lipgloss.Width(l), w, "%dx%d: %q", w, h, l)
			}
		}
	}
}

func TestViewFitsNinetyPercentHeight(t *testing.T) {
	for _, h := range []int{15, 30, 40} {
		rows := 0
		for l := range strings.SplitSeq(sized(120, h).View(), "\n") {
			if strings.TrimSpace(l) != "" {
				rows++
			}
		}
		assert.LessOrEqual(t, rows, h*9/10, "height %d", h)
	}
}
