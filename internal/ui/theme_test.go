package ui

import (
	"math"
	"reflect"
	"strconv"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var wantThemes = []string{
	"branch",
	"ayu-dark", "ayu-mirage", "carbonfox",
	"catppuccin-frappe", "catppuccin-latte", "catppuccin-macchiato", "catppuccin-mocha", "cobalt2", "dayfox",
	"doom-one", "dracula", "everforest-dark", "flexoki-dark", "flexoki-light",
	"github-dark", "github-dark-dimmed", "github-light",
	"gruvbox-dark", "gruvbox-light", "gruvbox-material-dark", "horizon", "iceberg-dark", "iceberg-light",
	"kanagawa", "kanagawa-dragon", "kanagawa-lotus", "light-owl",
	"material-darker", "material-oceanic", "material-palenight", "monokai", "monokai-pro", "moonfly",
	"night-owl", "nightfly", "nightfox", "nord", "one-dark", "one-light", "oxocarbon", "poimandres",
	"rose-pine", "rose-pine-dawn", "solarized-dark", "solarized-light", "sonokai", "synthwave-84",
	"tokyo-night", "tokyo-night-day", "tokyo-night-storm", "tomorrow-night", "vesper", "zenburn",
}

func TestBranchKeepsDefaultValues(t *testing.T) {
	want := Theme{
		Name: "branch", Variant: "dark", Bg: "#111111", Panel: "#1A1A1A", Border: "#2E2E2E", Selection: "#2A1A14",
		Text: "#EDEDED", Muted: "#8A8A8A", Accent: "#FF6A3D", Match: "#FFD166",
		Live: "#4CC38A", Stale: "#F2A93B", Gone: "#8A8A8A",
		AgentClaude: "#D99A6C", AgentCodex: "#7FA8D9", AgentCopilot: "#6CC4C0", AgentGemini: "#D98BB8", AgentGrok: "#A99BD9",
	}
	assert.Equal(t, want, Branch)
}

func TestThemeNames(t *testing.T) {
	assert.Equal(t, wantThemes, ThemeNames())
}

func TestEveryThemeSetsEveryRole(t *testing.T) {
	for _, th := range Themes() {
		v := reflect.ValueOf(th)
		for i := range v.NumField() {
			s := v.Field(i).String()
			name := v.Type().Field(i).Name
			assert.NotEmpty(t, s, "%s: %s", th.Name, name)
			if name != "Name" && name != "Variant" {
				assert.NotNil(t, hexRGB(t, s), "%s: %s %q not #RRGGBB", th.Name, name, s)
			}
		}
	}
}

func TestThemeContrast(t *testing.T) {
	for _, th := range Themes() {
		roles := map[string]lipgloss.Color{"text": th.Text, "muted": th.Muted, "accent": th.Accent, "match": th.Match}
		for role, c := range roles {
			assert.GreaterOrEqual(t, contrast(t, c, th.Bg), 4.5, "%s: %s %s on %s", th.Name, role, c, th.Bg)
		}
	}
}

func TestThemeByName(t *testing.T) {
	cases := []struct {
		name, want, errHas string
	}{
		{"branch", "branch", ""},
		{"nord", "nord", ""},
		{"", "", "available: branch, ayu-dark"},
		{"neon", "", "neon"},
	}
	for _, c := range cases {
		th, err := ThemeByName(c.name)
		if c.errHas != "" {
			require.ErrorContains(t, err, c.errHas, "name %q", c.name)
			continue
		}
		require.NoError(t, err, "name %q", c.name)
		assert.Equal(t, c.want, th.Name, "name %q", c.name)
	}
}

func hexRGB(t *testing.T, hex string) []float64 {
	t.Helper()
	if len(hex) != 7 || hex[0] != '#' {
		return nil
	}
	out := make([]float64, 3)
	for i := range out {
		n, err := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		if err != nil {
			return nil
		}
		out[i] = float64(n) / 255
	}
	return out
}

func luminance(t *testing.T, c lipgloss.Color) float64 {
	t.Helper()
	rgb := hexRGB(t, string(c))
	require.NotNil(t, rgb, "bad color %q", c)
	for i, v := range rgb {
		if v <= 0.03928 {
			rgb[i] = v / 12.92
		} else {
			rgb[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*rgb[0] + 0.7152*rgb[1] + 0.0722*rgb[2]
}

func contrast(t *testing.T, a, b lipgloss.Color) float64 {
	t.Helper()
	la, lb := luminance(t, a), luminance(t, b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}
