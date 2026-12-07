package ui

import (
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

var wantThemes = []string{
	"branch",
	"catppuccin-mocha", "catppuccin-macchiato", "catppuccin-frappe", "catppuccin-latte",
	"nord", "dracula", "gruvbox-dark", "gruvbox-light", "tokyo-night",
	"rose-pine", "rose-pine-dawn", "solarized-dark", "solarized-light",
	"everforest-dark", "kanagawa", "one-dark",
}

func TestBranchKeepsDefaultValues(t *testing.T) {
	want := Theme{
		Name: "branch", Bg: "#111111", Panel: "#1A1A1A", Border: "#2E2E2E", Selection: "#2A1A14",
		Text: "#EDEDED", Muted: "#8A8A8A", Accent: "#FF6A3D", Match: "#FFD166",
		Live: "#4CC38A", Stale: "#F2A93B", Gone: "#8A8A8A",
		AgentClaude: "#D99A6C", AgentCodex: "#7FA8D9", AgentCopilot: "#6CC4C0", AgentGemini: "#D98BB8", AgentGrok: "#A99BD9",
	}
	if Branch != want {
		t.Errorf("got %+v", Branch)
	}
}

func TestThemeNames(t *testing.T) {
	if got := ThemeNames(); !slices.Equal(got, wantThemes) {
		t.Errorf("got %v", got)
	}
}

func TestEveryThemeSetsEveryRole(t *testing.T) {
	for _, th := range Themes() {
		v := reflect.ValueOf(th)
		for i := range v.NumField() {
			s := v.Field(i).String()
			name := v.Type().Field(i).Name
			if s == "" {
				t.Errorf("%s: %s empty", th.Name, name)
			}
			if name != "Name" && hexRGB(t, s) == nil {
				t.Errorf("%s: %s %q not #RRGGBB", th.Name, name, s)
			}
		}
	}
}

func TestThemeContrast(t *testing.T) {
	for _, th := range Themes() {
		roles := map[string]lipgloss.Color{"text": th.Text, "muted": th.Muted, "accent": th.Accent, "match": th.Match}
		for role, c := range roles {
			if r := contrast(t, c, th.Bg); r < 4.5 {
				t.Errorf("%s: %s %s on %s is %.2f:1", th.Name, role, c, th.Bg, r)
			}
		}
	}
}

func TestThemeByName(t *testing.T) {
	cases := []struct {
		name, want, errHas string
	}{
		{"branch", "branch", ""},
		{"nord", "nord", ""},
		{"", "", "available: branch, catppuccin-mocha"},
		{"neon", "", "neon"},
	}
	for _, c := range cases {
		th, err := ThemeByName(c.name)
		if c.errHas != "" {
			if err == nil || !strings.Contains(err.Error(), c.errHas) {
				t.Errorf("%q: err %v", c.name, err)
			}
			continue
		}
		if err != nil || th.Name != c.want {
			t.Errorf("%q: got %q err %v", c.name, th.Name, err)
		}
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
	if rgb == nil {
		t.Fatalf("bad color %q", c)
	}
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
