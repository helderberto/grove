package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDashViewRenders(t *testing.T) {
	out := newDash().View()
	for _, want := range []string{"1 Trees", "2 Sessions", "Preview", "grove", "grove/feat", "empty", "fix parser", "tune prompt", "Repo", "First prompt", "id-1", "resume", "v diff"} {
		assert.Contains(t, out, want)
	}
	lines := strings.Split(out, "\n")
	assert.Len(t, lines, 40)
	for _, l := range lines {
		assert.LessOrEqual(t, lipgloss.Width(l), 120, "line %q", l)
	}
}

func TestDashViewPreviewFollowsSelection(t *testing.T) {
	d, _ := pressDash(newDash(), typed("j"))
	out := d.View()
	assert.Contains(t, out, "id-4")
	assert.NotContains(t, out, "id-1")
}

func TestDashViewTooSmallOrQuitting(t *testing.T) {
	assert.Empty(t, NewDash(sampleTrees(), DashOptions{}).View(), "unsized")
	d, cmd := pressDash(newDash(), typed("q"))
	assert.Empty(t, d.View(), "quitting")
	require.NotNil(t, cmd)
	assert.IsType(t, tea.QuitMsg{}, cmd())
}

func TestDashViewFocusedBorderColor(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	accent := termenv.TrueColor.Color(string(Branch.Accent)).Sequence(false)
	inactive := termenv.TrueColor.Color(string(Branch.Border)).Sequence(false)
	cases := []struct {
		name          string
		keys          []tea.Msg
		focused, idle string
	}{
		{"trees focused", nil, "1 Trees", "2 Sessions"},
		{"sessions focused", []tea.Msg{typed("2")}, "2 Sessions", "1 Trees"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, _ := pressDash(newDash(), c.keys...)
			out := d.View()
			assert.Contains(t, borderBefore(out, c.focused), accent, "%s border lacks accent", c.focused)
			idle := borderBefore(out, c.idle)
			assert.Contains(t, idle, inactive, "%s border not inactive", c.idle)
			assert.NotContains(t, idle, accent, "%s border not inactive", c.idle)
		})
	}
}

func TestDashViewUsesTheme(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	for _, th := range []Theme{Branch, nordTheme(t)} {
		t.Run(th.Name, func(t *testing.T) {
			d := NewDash(sampleTrees(), DashOptions{Theme: th})
			next, _ := d.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
			accent := termenv.TrueColor.Color(string(th.Accent)).Sequence(false)
			assert.Contains(t, next.(Dash).View(), accent, "view lacks %s accent", th.Name)
		})
	}
}

func borderBefore(view, title string) string {
	for l := range strings.SplitSeq(view, "\n") {
		if before, _, ok := strings.Cut(l, title); ok {
			return before
		}
	}
	return ""
}

func TestDashSessionRowShowsTitle(t *testing.T) {
	t.Parallel()
	trees := sampleTrees()
	trees[0].Sessions[0].Title = "Parser rewrite"
	d := NewDash(trees, DashOptions{Now: func() time.Time { return time.Date(2026, 1, 3, 3, 0, 0, 0, time.UTC) }})
	out := strings.Join(d.sessionRows(60, 5), "\n")
	assert.Contains(t, out, "Parser rewrite")
	assert.NotContains(t, out, "fix parser")
}
