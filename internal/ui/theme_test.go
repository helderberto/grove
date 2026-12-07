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
		{Bg, "#111111"}, {Panel, "#1A1A1A"}, {BorderInactive, "#2E2E2E"},
		{Accent, "#FF6A3D"}, {SelectionBg, "#2A1A14"}, {FuzzyMatch, "#FFD166"},
		{Text, "#EDEDED"}, {Muted, "#8A8A8A"}, {Live, "#4CC38A"},
		{Stale, "#F2A93B"}, {Gone, "#8A8A8A"}, {AgentClaude, "#D99A6C"},
		{AgentCodex, "#7FA8D9"}, {AgentGrok, "#A99BD9"}, {AgentCopilot, "#6CC4C0"},
		{AgentGemini, "#D98BB8"},
	}
	for _, c := range cases {
		if string(c.got) != c.want {
			t.Errorf("got %s want %s", c.got, c.want)
		}
	}
}
