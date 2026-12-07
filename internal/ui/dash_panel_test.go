package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestPanelRender(t *testing.T) {
	out := panel{Title: "1 Trees", Body: []string{"a", "b", "c", "d"}, Width: 20, Height: 5}.render()
	lines := strings.Split(out, "\n")
	if len(lines) != 5 {
		t.Fatalf("height %d\n%s", len(lines), out)
	}
	for _, l := range lines {
		if w := lipgloss.Width(l); w != 20 {
			t.Errorf("width %d: %q", w, l)
		}
	}
	if !strings.HasPrefix(lines[0], "╭─1 Trees") || !strings.Contains(out, "c") || strings.Contains(out, "d") {
		t.Errorf("render:\n%s", out)
	}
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
			if w := lipgloss.Width(out); w != 20 || !strings.Contains(out, c.want) || !strings.Contains(out, c.row.Right) {
				t.Errorf("width %d: %q", w, out)
			}
			if sel != strings.Contains(out, "▌") {
				t.Errorf("selected %v: %q", sel, out)
			}
		}
	}
}

func TestListWindow(t *testing.T) {
	cases := []struct{ cursor, height, want int }{
		{0, 5, 0}, {4, 5, 0}, {5, 5, 1}, {9, 5, 5},
	}
	for _, c := range cases {
		if got := listWindow(c.cursor, c.height); got != c.want {
			t.Errorf("%+v: got %d", c, got)
		}
	}
}
