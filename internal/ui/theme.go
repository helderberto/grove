package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Theme struct {
	Name                                                          string
	Bg, Panel, Border, Selection                                  lipgloss.Color
	Text, Muted, Accent, Match                                    lipgloss.Color
	Live, Stale, Gone                                             lipgloss.Color
	AgentClaude, AgentCodex, AgentCopilot, AgentGemini, AgentGrok lipgloss.Color
}

var Branch = Theme{
	Name: "branch", Bg: "#111111", Panel: "#1A1A1A", Border: "#2E2E2E", Selection: "#2A1A14",
	Text: "#EDEDED", Muted: "#8A8A8A", Accent: "#FF6A3D", Match: "#FFD166",
	Live: "#4CC38A", Stale: "#F2A93B", Gone: "#8A8A8A",
	AgentClaude: "#D99A6C", AgentCodex: "#7FA8D9", AgentCopilot: "#6CC4C0", AgentGemini: "#D98BB8", AgentGrok: "#A99BD9",
}

func Themes() []Theme {
	return []Theme{
		Branch,
		catppuccinMocha, catppuccinMacchiato, catppuccinFrappe, catppuccinLatte,
		nord, dracula, gruvboxDark, gruvboxLight, tokyoNight,
		rosePine, rosePineDawn, solarizedDark, solarizedLight,
		everforestDark, kanagawa, oneDark,
	}
}

func ThemeNames() []string {
	var names []string
	for _, t := range Themes() {
		names = append(names, t.Name)
	}
	return names
}

func ThemeByName(name string) (Theme, error) {
	for _, t := range Themes() {
		if t.Name == name {
			return t, nil
		}
	}
	return Theme{}, fmt.Errorf("unknown theme %q, available: %s", name, strings.Join(ThemeNames(), ", "))
}
