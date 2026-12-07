package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func Swatch(t Theme) string {
	colors := []lipgloss.Color{
		t.Text, t.Muted, t.Accent, t.Match, t.Live, t.Stale, t.Gone,
		t.AgentClaude, t.AgentCodex, t.AgentCopilot, t.AgentGemini, t.AgentGrok,
	}
	bg := lipgloss.NewStyle().Background(t.Bg)
	var b strings.Builder
	b.WriteString(bg.Render(" "))
	for _, c := range colors {
		b.WriteString(bg.Foreground(c).Render("■ "))
	}
	return b.String()
}
