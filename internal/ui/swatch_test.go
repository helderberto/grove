package ui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
)

func TestSwatch(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	nord := nordTheme(t)
	out := Swatch(nord)
	assert.NotContains(t, out, "\n", "not one line")
	for _, c := range []lipgloss.Color{nord.Bg, nord.Text, nord.Muted, nord.Accent, nord.Match, nord.Live, nord.AgentGrok} {
		seq := termenv.TrueColor.Color(string(c)).Sequence(false)
		if c == nord.Bg {
			seq = termenv.TrueColor.Color(string(c)).Sequence(true)
		}
		assert.Contains(t, out, seq, "missing %s", c)
	}
}
