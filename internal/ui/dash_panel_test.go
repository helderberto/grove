package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPanelRender(t *testing.T) {
	out := panel{Title: "1 Trees", Body: []string{"a", "b", "c", "d"}, Width: 20, Height: 5}.render()
	lines := strings.Split(out, "\n")
	require.Len(t, lines, 5, out)
	for _, l := range lines {
		assert.Equal(t, 20, lipgloss.Width(l), "line %q", l)
	}
	assert.True(t, strings.HasPrefix(lines[0], "╭─1 Trees"), out)
	assert.Contains(t, out, "c")
	assert.NotContains(t, out, "d")
}

func TestDashRowFitsWidth(t *testing.T) {
	cases := []struct {
		row  dashRow
		want string
	}{
		{dashRow{Label: "grove", Right: "2"}, "grove"},
		{dashRow{Icon: "●", Label: strings.Repeat("x", 50), Right: "3h"}, "…"},
	}
	for _, c := range cases {
		for _, sel := range []bool{false, true} {
			out := c.row.render(rowStyle{Width: 20, Selected: sel})
			assert.Equal(t, 20, lipgloss.Width(out), "%q", out)
			assert.Contains(t, out, c.want)
			assert.Contains(t, out, c.row.Right)
			assert.Equal(t, sel, strings.Contains(out, "▌"), "selected %v: %q", sel, out)
		}
	}
}

func TestListWindow(t *testing.T) {
	cases := []struct{ cursor, height, want int }{
		{0, 5, 0}, {4, 5, 0}, {5, 5, 1}, {9, 5, 5},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, listWindow(c.cursor, c.height), "%+v", c)
	}
}
