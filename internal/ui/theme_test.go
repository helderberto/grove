package ui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestPaletteValues(t *testing.T) {
	cases := []struct {
		got  lipgloss.Color
		want string
	}{
		{Bg, "#141A16"}, {Panel, "#1B231E"}, {BorderInactive, "#2C3A31"},
		{Accent, "#9CCB6B"}, {SelectionBg, "#24331F"}, {FuzzyMatch, "#E0B062"},
		{Text, "#E3E8DD"}, {Muted, "#7E8C80"}, {Live, "#7FD1AE"},
		{Stale, "#E0B062"}, {Gone, "#D9705B"}, {AgentClaude, "#D99A6C"},
		{AgentCodex, "#7FA8D9"},
	}
	for _, c := range cases {
		if string(c.got) != c.want {
			t.Errorf("got %s want %s", c.got, c.want)
		}
	}
}
