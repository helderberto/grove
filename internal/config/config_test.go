package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	got, err := Path()
	require.NoError(t, err)
	assert.Equal(t, "/xdg/grove/config.toml", got)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/u")
	got, err = Path()
	require.NoError(t, err)
	assert.Equal(t, "/home/u/.config/grove/config.toml", got)
}

func TestLoad(t *testing.T) {
	cases := []struct {
		name, body string
		want       Config
		errHas     []string
	}{
		{name: "valid", body: "theme = \"branch\"\nkeymap = \"vim\"\nshow_gone = true\n", want: Config{Theme: "branch", Keymap: "vim", ShowGone: true}},
		{name: "group by repo", body: "group_by_repo = true\n", want: Config{Theme: "branch", Keymap: "default", GroupByRepo: true}},
		{name: "group by repo bad type", body: "group_by_repo = \"yes\"\n", errHas: []string{"group_by_repo"}},
		{name: "partial", body: "keymap = \"vim\"\n", want: Config{Theme: "branch", Keymap: "vim"}},
		{name: "unknown key", body: "colour = \"red\"\n", errHas: []string{"colour", "theme", "keymap", "show_gone", "group_by_repo", "themes"}},
		{name: "bad keymap", body: "keymap = \"emacs\"\n", errHas: []string{"keymap", "emacs", "default", "vim"}},
		{name: "theme left to the ui", body: "theme = \"nord\"\n", want: Config{Theme: "nord", Keymap: "default"}},
		{name: "auto theme", body: "theme = \"auto\"\n", want: Config{Theme: "auto", Keymap: "default"}},
		{name: "dark and light", body: "theme_dark = \"nord\"\ntheme_light = \"gruvbox-light\"\n", want: Config{Theme: "branch", Keymap: "default", ThemeDark: "nord", ThemeLight: "gruvbox-light"}},
		{name: "bad dark type", body: "theme_dark = 1\n", errHas: []string{"theme_dark"}},
		{name: "unknown key lists dark and light", body: "colour = \"red\"\n", errHas: []string{"theme_dark", "theme_light"}},
		{name: "bad type", body: "show_gone = \"yes\"\n", errHas: []string{"show_gone"}},
		{name: "custom theme", body: "[themes.mine]\nbase = \"nord\"\naccent = \"#FF0000\"\n", want: Config{Theme: "branch", Keymap: "default", Themes: map[string]map[string]string{"mine": {"base": "nord", "accent": "#FF0000"}}}},
		{name: "custom theme bad type", body: "[themes.mine]\naccent = 1\n", errHas: []string{"accent"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			require.NoError(t, os.WriteFile(path, []byte(c.body), 0o600))
			got, err := Load(path)
			if c.errHas == nil {
				require.NoError(t, err)
				assert.Equal(t, withDefaultPair(c.want), got)
				return
			}
			require.Error(t, err)
			for _, s := range c.errHas {
				assert.ErrorContains(t, err, s)
			}
		})
	}
}

func TestLoadMissingFileIsDefault(t *testing.T) {
	got, err := Load(filepath.Join(t.TempDir(), "nope.toml"))
	require.NoError(t, err)
	assert.Equal(t, Default(), got)
	assert.Equal(t, Config{Theme: "branch", Keymap: "default", ThemeDark: "branch", ThemeLight: "catppuccin-latte"}, Default())
}

func withDefaultPair(c Config) Config {
	if c.ThemeDark == "" {
		c.ThemeDark = "branch"
	}
	if c.ThemeLight == "" {
		c.ThemeLight = "catppuccin-latte"
	}
	return c
}
