package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestSwatch(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	out := Swatch(nord)
	if strings.Contains(out, "\n") {
		t.Errorf("not one line: %q", out)
	}
	for _, c := range []lipgloss.Color{nord.Bg, nord.Text, nord.Muted, nord.Accent, nord.Match, nord.Live, nord.AgentGrok} {
		seq := termenv.TrueColor.Color(string(c)).Sequence(false)
		if c == nord.Bg {
			seq = termenv.TrueColor.Color(string(c)).Sequence(true)
		}
		if !strings.Contains(out, seq) {
			t.Errorf("missing %s: %q", c, out)
		}
	}
}
