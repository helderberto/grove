package cli

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomThemePicked(t *testing.T) {
	cases := []struct {
		name, body       string
		args             []string
		wantName         string
		wantAccent, wBg  lipgloss.Color
		warnHas, warnNot string
	}{
		{name: "inherits base", body: "theme = \"mine\"\n[themes.mine]\nbase = \"nord\"\naccent = \"#FF0000\"\n", wantName: "mine", wantAccent: "#FF0000", wBg: "#2E3440", warnNot: "overrides"},
		{name: "via flag", body: "[themes.mine]\naccent = \"#FF0000\"\n", args: []string{"--theme", "mine"}, wantName: "mine", wantAccent: "#FF0000", wBg: ui.Branch.Bg, warnNot: "overrides"},
		{name: "clash with built-in wins and warns", body: "theme = \"nord\"\n[themes.nord]\naccent = \"#FF0000\"\n", wantName: "nord", wantAccent: "#FF0000", wBg: ui.Branch.Bg, warnHas: "custom theme \"nord\" overrides the built-in one"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
			withConfig(t, h, c.body)
			require.Equal(t, 0, Run(t.Context(), c.args, h.env), h.errOut.String())
			got := h.picked.opts.Theme
			assert.Equal(t, c.wantName, got.Name)
			assert.Equal(t, c.wantAccent, got.Accent)
			assert.Equal(t, c.wBg, got.Bg)
			if c.warnHas != "" {
				assert.Contains(t, h.errOut.String(), c.warnHas)
			}
			if c.warnNot != "" {
				assert.NotContains(t, h.errOut.String(), c.warnNot)
			}
		})
	}
}

func TestInvalidCustomThemeExits2(t *testing.T) {
	cases := []struct {
		name, body string
		args       []string
		errHas     string
	}{
		{"invalid hex", "[themes.mine]\naccent = \"red\"\n", nil, "themes.mine.accent"},
		{"unknown role", "[themes.mine]\nglow = \"#FF0000\"\n", nil, "themes.mine.glow"},
		{"themes command", "[themes.mine]\nglow = \"#FF0000\"\n", []string{"themes"}, "themes.mine.glow"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
			withConfig(t, h, c.body)
			assert.Equal(t, 2, Run(t.Context(), c.args, h.env))
			assert.False(t, h.picked.ran, "picker should not run")
			for _, want := range []string{c.errHas, h.env.ConfigPath} {
				assert.Contains(t, h.errOut.String(), want)
			}
		})
	}
}

func TestThemesListsCustomThemes(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "[themes.zed]\naccent = \"#FF0000\"\n[themes.mine]\nbase = \"nord\"\n[themes.nord]\naccent = \"#FF0000\"\n")
	require.Equal(t, 0, Run(t.Context(), []string{"themes"}, h.env), h.errOut.String())
	lines := strings.Split(strings.TrimSuffix(h.out.String(), "\n"), "\n")
	want := append([]string{"auto"}, append(ui.ThemeNames(), "mine", "zed")...)
	require.Len(t, lines, len(want), h.out.String())
	for i, name := range want {
		fields := strings.Fields(lines[i])
		require.NotEmpty(t, fields, "line %d: %q", i, lines[i])
		assert.Equal(t, name, fields[0], "line %d: %q", i, lines[i])
	}
	assert.Contains(t, h.errOut.String(), "\"nord\" overrides")
}
