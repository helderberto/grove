package ui

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var hexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

func roles(t *Theme) map[string]*lipgloss.Color {
	return map[string]*lipgloss.Color{
		"bg": &t.Bg, "panel": &t.Panel, "border": &t.Border, "selection": &t.Selection,
		"text": &t.Text, "muted": &t.Muted, "accent": &t.Accent, "match": &t.Match,
		"live": &t.Live, "stale": &t.Stale, "gone": &t.Gone,
		"agent_claude": &t.AgentClaude, "agent_codex": &t.AgentCodex, "agent_copilot": &t.AgentCopilot,
		"agent_gemini": &t.AgentGemini, "agent_grok": &t.AgentGrok,
	}
}

func CustomTheme(name string, spec map[string]string) (Theme, error) {
	key := "themes." + name + "."
	baseName := spec["base"]
	if baseName == "" {
		baseName = Branch.Name
	}
	t, err := ThemeByName(baseName)
	if err != nil {
		return Theme{}, fmt.Errorf("%sbase: %w", key, err)
	}
	t.Name = name
	slots := roles(&t)
	for _, role := range slices.Sorted(maps.Keys(spec)) {
		if role == "base" {
			continue
		}
		value := spec[role]
		if role == "variant" {
			if err := checkVariant(value); err != nil {
				return Theme{}, fmt.Errorf("%s%s: %w", key, role, err)
			}
			t.Variant = value
			continue
		}
		slot, ok := slots[role]
		if !ok {
			return Theme{}, fmt.Errorf("%s%s: unknown role, allowed: base, variant, %s", key, role, strings.Join(roleNames(), ", "))
		}
		if !hexColor.MatchString(value) {
			return Theme{}, fmt.Errorf("%s%s: invalid hex %q, want #RRGGBB", key, role, value)
		}
		*slot = lipgloss.Color(value)
	}
	return t, nil
}

func roleNames() []string {
	return slices.Sorted(maps.Keys(roles(&Theme{})))
}

func WithCustom(custom []Theme) (themes []Theme, clashes []string) {
	themes = Themes()
	for _, c := range custom {
		i := slices.IndexFunc(themes, func(t Theme) bool { return t.Name == c.Name })
		if i < 0 {
			themes = append(themes, c)
			continue
		}
		themes[i] = c
		clashes = append(clashes, c.Name)
	}
	return themes, clashes
}

func Lookup(themes []Theme, name string) (Theme, error) {
	var names []string
	for _, t := range themes {
		if t.Name == name {
			return t, nil
		}
		names = append(names, t.Name)
	}
	return Theme{}, fmt.Errorf("unknown theme %q, available: %s", name, strings.Join(names, ", "))
}

func checkVariant(v string) error {
	if v != VariantDark && v != VariantLight {
		return fmt.Errorf("want %s or %s, got %q", VariantDark, VariantLight, v)
	}
	return nil
}
