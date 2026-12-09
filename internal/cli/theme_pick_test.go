package cli

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type chooserCall struct {
	opts ui.ChooserOptions
	ran  bool
}

func terminalHarness(t *testing.T, body string, name string, ok bool, err error) (*harness, *chooserCall) {
	t.Helper()
	h := newHarness()
	withConfig(t, h, body)
	call := &chooserCall{}
	h.env.IsTerminal = func() bool { return true }
	h.env.ChooseTheme = func(o ui.ChooserOptions) (string, bool, error) {
		call.opts, call.ran = o, true
		return name, ok, err
	}
	return h, call
}

func TestThemesOpensChooserOnTerminal(t *testing.T) {
	h, call := terminalHarness(t, "theme = \"dracula\"\nkeymap = \"vim\"\n", "nord", true, nil)
	require.Equal(t, 0, Run(t.Context(), []string{"themes"}, h.env), h.errOut.String())
	require.True(t, call.ran)
	assert.Equal(t, "dracula", call.opts.Current)
	assert.Equal(t, "dracula", call.opts.Theme.Name)
	assert.Equal(t, "vim", call.opts.Keymap)
	assert.Equal(t, defaultHeight, call.opts.Height)
	assert.Len(t, call.opts.Themes, len(ui.ThemeNames())+1)
	assert.Equal(t, "theme = \"nord\" saved to "+h.env.ConfigPath+"\n", h.out.String())
	body, err := os.ReadFile(h.env.ConfigPath)
	require.NoError(t, err)
	assert.Contains(t, string(body), "theme = \"nord\"")
	assert.Contains(t, string(body), "keymap = \"vim\"")
}

func TestThemesChooserHeightFlag(t *testing.T) {
	h, call := terminalHarness(t, "", "", false, nil)
	require.Equal(t, 0, Run(t.Context(), []string{"themes", "--height", "20"}, h.env))
	assert.Equal(t, 20, call.opts.Height)
}

func TestThemesChooserIncludesCustom(t *testing.T) {
	h, call := terminalHarness(t, "[themes.mine]\naccent = \"#112233\"\n", "", false, nil)
	require.Equal(t, 0, Run(t.Context(), []string{"themes"}, h.env), h.errOut.String())
	var names []string
	for _, th := range call.opts.Themes {
		names = append(names, th.Name)
	}
	assert.Contains(t, names, "mine")
}

func TestThemesChooserCancelLeavesConfig(t *testing.T) {
	h, _ := terminalHarness(t, "", "", false, nil)
	require.Equal(t, 0, Run(t.Context(), []string{"themes"}, h.env))
	assert.Empty(t, h.out.String())
	_, err := os.Stat(h.env.ConfigPath)
	assert.True(t, os.IsNotExist(err), "no file created")
}

func TestThemesChooserErrorExits1(t *testing.T) {
	h, _ := terminalHarness(t, "", "", false, errors.New("no tty"))
	assert.Equal(t, 1, Run(t.Context(), []string{"themes"}, h.env))
	assert.Contains(t, h.errOut.String(), "no tty")
}

func TestThemesChooserCreatesMissingConfig(t *testing.T) {
	h, _ := terminalHarness(t, "", "nord", true, nil)
	require.Equal(t, 0, Run(t.Context(), []string{"themes"}, h.env))
	body, err := os.ReadFile(h.env.ConfigPath)
	require.NoError(t, err)
	assert.Contains(t, string(body), "theme = \"nord\"")
}

func TestThemesPlainListWhenNotTerminal(t *testing.T) {
	h, call := terminalHarness(t, "", "nord", true, nil)
	h.env.IsTerminal = func() bool { return false }
	require.Equal(t, 0, Run(t.Context(), []string{"themes"}, h.env))
	assert.False(t, call.ran, "no picker when piped")
	assert.Len(t, strings.Split(strings.TrimSpace(h.out.String()), "\n"), len(ui.ThemeNames())+1)
}

func TestThemesSetsNamedTheme(t *testing.T) {
	for _, terminal := range []bool{true, false} {
		h, call := terminalHarness(t, "# my config\ntheme = \"dracula\"\n", "", false, nil)
		h.env.IsTerminal = func() bool { return terminal }
		require.Equal(t, 0, Run(t.Context(), []string{"themes", "nord"}, h.env), h.errOut.String())
		assert.False(t, call.ran)
		assert.Equal(t, "theme = \"nord\" saved to "+h.env.ConfigPath+"\n", h.out.String())
		body, err := os.ReadFile(h.env.ConfigPath)
		require.NoError(t, err)
		assert.Equal(t, "# my config\ntheme = \"nord\"\n", string(body))
	}
}

func TestThemesSetsCustomTheme(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "[themes.mine]\naccent = \"#112233\"\n")
	require.Equal(t, 0, Run(t.Context(), []string{"themes", "mine"}, h.env), h.errOut.String())
	body, err := os.ReadFile(h.env.ConfigPath)
	require.NoError(t, err)
	assert.Contains(t, string(body), "theme = \"mine\"")
}

func TestThemesUnknownNameExits2(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "")
	assert.Equal(t, 2, Run(t.Context(), []string{"themes", "neon"}, h.env))
	for _, want := range []string{"neon", "branch", "nord"} {
		assert.Contains(t, h.errOut.String(), want)
	}
	assert.Empty(t, h.out.String())
	_, err := os.Stat(h.env.ConfigPath)
	assert.True(t, os.IsNotExist(err), "no file created")
}

func TestThemesExtraArgsExit2(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "")
	assert.Equal(t, 2, Run(t.Context(), []string{"themes", "nord", "dracula"}, h.env))
	assert.Contains(t, h.errOut.String(), "usage")
}
