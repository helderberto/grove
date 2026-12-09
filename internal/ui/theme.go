package ui

import (
	"slices"

	"github.com/charmbracelet/lipgloss"
)

type Theme struct {
	Name, Variant                                                 string
	Bg, Panel, Border, Selection                                  lipgloss.Color
	Text, Muted, Accent, Match                                    lipgloss.Color
	Live, Stale, Gone                                             lipgloss.Color
	AgentClaude, AgentCodex, AgentCopilot, AgentGemini, AgentGrok lipgloss.Color
}

const (
	AutoTheme    = "auto"
	VariantDark  = "dark"
	VariantLight = "light"
)

var Branch = Theme{
	Name: "branch", Variant: VariantDark, Bg: "#111111", Panel: "#1A1A1A", Border: "#2E2E2E", Selection: "#2A1A14",
	Text: "#EDEDED", Muted: "#8A8A8A", Accent: "#FF6A3D", Match: "#FFD166",
	Live: "#4CC38A", Stale: "#F2A93B", Gone: "#8A8A8A",
	AgentClaude: "#D99A6C", AgentCodex: "#7FA8D9", AgentCopilot: "#6CC4C0", AgentGemini: "#D98BB8", AgentGrok: "#A99BD9",
}

// Themes panics only on a broken embedded file, which the theme tests catch before release.
func Themes() []Theme {
	ts, err := builtins()
	if err != nil {
		panic(err)
	}
	return slices.Clone(ts)
}

func ThemeNames() []string {
	var names []string
	for _, t := range Themes() {
		names = append(names, t.Name)
	}
	return names
}

func ThemeByName(name string) (Theme, error) {
	return Lookup(Themes(), name)
}
