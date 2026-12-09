package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func background(dark bool) func() bool { return func() bool { return dark } }

func TestAutoThemePicksByBackground(t *testing.T) {
	cases := []struct {
		name, body string
		args       []string
		dark       func() bool
		want       string
	}{
		{"dark terminal", "theme = \"auto\"\n", nil, background(true), "branch"},
		{"light terminal", "theme = \"auto\"\n", nil, background(false), "catppuccin-latte"},
		{"no detection falls back to dark", "theme = \"auto\"\n", nil, nil, "branch"},
		{"flag", "", []string{"--theme", "auto"}, background(false), "catppuccin-latte"},
		{"custom pair", "theme = \"auto\"\ntheme_dark = \"nord\"\ntheme_light = \"gruvbox-light\"\n", nil, background(false), "gruvbox-light"},
		{"custom dark", "theme = \"auto\"\ntheme_dark = \"nord\"\n", nil, background(true), "nord"},
		{"custom theme in pair", "theme = \"auto\"\ntheme_dark = \"mine\"\n[themes.mine]\naccent = \"#112233\"\n", nil, background(true), "mine"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
			withConfig(t, h, c.body)
			h.env.DarkBackground = c.dark
			require.Equal(t, 0, Run(t.Context(), c.args, h.env), h.errOut.String())
			got := h.picked.opts.Theme
			assert.Equal(t, "auto", got.Name)
			assert.Equal(t, accentOf(t, c.want), string(got.Accent))
		})
	}
}

func accentOf(t *testing.T, name string) string {
	t.Helper()
	if name == "mine" {
		return "#112233"
	}
	th, err := ui.ThemeByName(name)
	require.NoError(t, err)
	return string(th.Accent)
}

func TestAutoIsNotDetectedForOtherThemes(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	withConfig(t, h, "theme = \"nord\"\n")
	h.env.DarkBackground = func() bool {
		t.Error("terminal queried")
		return true
	}
	require.Equal(t, 0, Run(t.Context(), nil, h.env), h.errOut.String())
	assert.Equal(t, "nord", h.picked.opts.Theme.Name)
	require.NotNil(t, h.picked.opts.Auto)
}

func TestPickerAutoOffersResolvedTheme(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	withConfig(t, h, "theme = \"nord\"\n")
	h.env.DarkBackground = background(false)
	require.Equal(t, 0, Run(t.Context(), nil, h.env), h.errOut.String())
	got := h.picked.opts.Auto()
	latte, err := ui.ThemeByName("catppuccin-latte")
	require.NoError(t, err)
	latte.Name = "auto"
	assert.Equal(t, latte, got)
}

func TestBadAutoPairExits2(t *testing.T) {
	cases := []struct{ name, body, key string }{
		{"dark", "theme_dark = \"neon\"\n", "theme_dark"},
		{"light", "theme_light = \"neon\"\n", "theme_light"},
		{"auto in pair", "theme_dark = \"auto\"\n", "theme_dark"},
		{"checked even when not auto", "theme = \"nord\"\ntheme_light = \"neon\"\n", "theme_light"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
			withConfig(t, h, c.body)
			assert.Equal(t, 2, Run(t.Context(), nil, h.env))
			assert.False(t, h.picked.ran)
			for _, want := range []string{c.key, "branch", "catppuccin-latte", "one-dark"} {
				assert.Contains(t, h.errOut.String(), want)
			}
		})
	}
}

func TestThemesListsAutoFirst(t *testing.T) {
	cases := []struct {
		name string
		body string
		dark func() bool
		want string
	}{
		{"dark", "", background(true), "auto"},
		{"light", "", background(false), "auto"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness()
			withConfig(t, h, c.body)
			h.env.DarkBackground = c.dark
			require.Equal(t, 0, Run(t.Context(), []string{"themes"}, h.env), h.errOut.String())
			first, _, _ := strings.Cut(h.out.String(), "\n")
			assert.Equal(t, c.want, strings.Fields(first)[0])
		})
	}
	h := newHarness()
	withConfig(t, h, "theme_light = \"nord\"\n")
	h.env.DarkBackground = background(false)
	require.Equal(t, 0, Run(t.Context(), []string{"themes"}, h.env))
	first, _, _ := strings.Cut(h.out.String(), "\n")
	assert.Equal(t, []string{"auto", "→", "nord"}, strings.Fields(first))
}

func TestThemesChooserStartsWithAuto(t *testing.T) {
	h, call := terminalHarness(t, "theme = \"auto\"\ntheme_dark = \"nord\"\n", "auto", true, nil)
	h.env.DarkBackground = background(true)
	require.Equal(t, 0, Run(t.Context(), []string{"themes"}, h.env), h.errOut.String())
	require.True(t, call.ran)
	assert.Equal(t, "auto", call.opts.Themes[0].Name)
	assert.Equal(t, "auto", call.opts.Current)
	assert.Equal(t, "auto", call.opts.Theme.Name)
	nord, err := ui.ThemeByName("nord")
	require.NoError(t, err)
	assert.Equal(t, nord.Accent, call.opts.Themes[0].Accent)
	assert.Equal(t, "theme = \"auto\" saved to "+h.env.ConfigPath+"\n", h.out.String())
	body, err := os.ReadFile(h.env.ConfigPath)
	require.NoError(t, err)
	assert.Contains(t, string(body), "theme = \"auto\"")
}

func TestThemesSetsAuto(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "theme = \"nord\"\n")
	require.Equal(t, 0, Run(t.Context(), []string{"themes", "auto"}, h.env), h.errOut.String())
	body, err := os.ReadFile(h.env.ConfigPath)
	require.NoError(t, err)
	assert.Equal(t, "theme = \"auto\"\n", string(body))
}

func TestSettingsPopupGetsResolvedAuto(t *testing.T) {
	h, call := settingsHarness(t, "theme = \"auto\"\ntheme_light = \"gruvbox-light\"\n", ui.Settings{}, false, nil)
	h.env.DarkBackground = background(false)
	require.Equal(t, 0, Run(t.Context(), []string{"settings"}, h.env), h.errOut.String())
	assert.Equal(t, "auto", call.cur.Theme)
	assert.Equal(t, "auto", call.opts.Theme.Name)
	require.NotNil(t, call.opts.Auto)
	gruvbox, err := ui.ThemeByName("gruvbox-light")
	require.NoError(t, err)
	assert.Equal(t, gruvbox.Accent, call.opts.Auto().Accent)
}
