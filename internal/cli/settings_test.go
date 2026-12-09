package cli

import (
	"errors"
	"os"
	"testing"

	"github.com/helderberto/grove/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type settingsCall struct {
	cur  ui.Settings
	opts ui.SettingsOptions
	ran  bool
}

func settingsHarness(t *testing.T, body string, out ui.Settings, saved bool, err error) (*harness, *settingsCall) {
	t.Helper()
	h := newHarness()
	withConfig(t, h, body)
	call := &settingsCall{}
	h.env.IsTerminal = func() bool { return true }
	h.env.EditSettings = func(cur ui.Settings, o ui.SettingsOptions) (ui.Settings, bool, error) {
		call.cur, call.opts, call.ran = cur, o, true
		return out, saved, err
	}
	return h, call
}

func TestSettingsPrintsKeyValuesWhenNotTerminal(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"defaults", "", "theme = \"branch\"\ntheme_dark = \"branch\"\ntheme_light = \"catppuccin-latte\"\nkeymap = \"default\"\nshow_gone = false\ngroup_by_repo = false\n"},
		{"auto pair", "theme = \"auto\"\ntheme_dark = \"nord\"\ntheme_light = \"gruvbox-light\"\n", "theme = \"auto\"\ntheme_dark = \"nord\"\ntheme_light = \"gruvbox-light\"\nkeymap = \"default\"\nshow_gone = false\ngroup_by_repo = false\n"},
		{"custom", "theme = \"nord\"\nkeymap = \"vim\"\nshow_gone = true\ngroup_by_repo = true\n", "theme = \"nord\"\ntheme_dark = \"branch\"\ntheme_light = \"catppuccin-latte\"\nkeymap = \"vim\"\nshow_gone = true\ngroup_by_repo = true\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h, call := settingsHarness(t, c.body, ui.Settings{}, false, nil)
			h.env.IsTerminal = func() bool { return false }
			require.Equal(t, 0, Run(t.Context(), []string{"settings"}, h.env), h.errOut.String())
			assert.False(t, call.ran)
			assert.Equal(t, c.want, h.out.String())
		})
	}
}

func TestSettingsOpensPopupOnTerminal(t *testing.T) {
	h, call := settingsHarness(t, "theme = \"dracula\"\nkeymap = \"vim\"\nshow_gone = true\n", ui.Settings{}, false, nil)
	require.Equal(t, 0, Run(t.Context(), []string{"settings"}, h.env), h.errOut.String())
	require.True(t, call.ran)
	assert.Equal(t, ui.Settings{Theme: "dracula", Keymap: "vim", ShowGone: true}, call.cur)
	assert.Equal(t, "dracula", call.opts.Theme.Name)
	assert.Equal(t, defaultHeight, call.opts.Height)
	assert.Empty(t, h.out.String())
}

func TestSettingsSavesChangedKeys(t *testing.T) {
	h, _ := settingsHarness(t, "# mine\ntheme = \"dracula\"\n", ui.Settings{Theme: "nord", Keymap: "vim", GroupByRepo: true}, true, nil)
	require.Equal(t, 0, Run(t.Context(), []string{"settings"}, h.env), h.errOut.String())
	assert.Equal(t, "theme = \"nord\", keymap = \"vim\", group_by_repo = true saved to "+h.env.ConfigPath+"\n", h.out.String())
	body, err := os.ReadFile(h.env.ConfigPath)
	require.NoError(t, err)
	assert.Contains(t, string(body), "# mine")
	assert.Contains(t, string(body), "theme = \"nord\"")
	assert.Contains(t, string(body), "keymap = \"vim\"")
	assert.Contains(t, string(body), "group_by_repo = true")
}

func TestSettingsNoChanges(t *testing.T) {
	h, _ := settingsHarness(t, "theme = \"nord\"\n", ui.Settings{Theme: "nord", Keymap: "default"}, true, nil)
	require.Equal(t, 0, Run(t.Context(), []string{"settings"}, h.env))
	assert.Equal(t, "no changes\n", h.out.String())
}

func TestSettingsCancelLeavesConfig(t *testing.T) {
	h, _ := settingsHarness(t, "", ui.Settings{Theme: "nord"}, false, nil)
	require.Equal(t, 0, Run(t.Context(), []string{"settings"}, h.env))
	assert.Empty(t, h.out.String())
	_, err := os.Stat(h.env.ConfigPath)
	assert.True(t, os.IsNotExist(err))
}

func TestSettingsCreatesMissingConfig(t *testing.T) {
	h, _ := settingsHarness(t, "", ui.Settings{Theme: "nord", Keymap: "default"}, true, nil)
	require.Equal(t, 0, Run(t.Context(), []string{"settings"}, h.env))
	body, err := os.ReadFile(h.env.ConfigPath)
	require.NoError(t, err)
	assert.Contains(t, string(body), "theme = \"nord\"")
}

func TestSettingsErrors(t *testing.T) {
	h, _ := settingsHarness(t, "", ui.Settings{}, false, errors.New("no tty"))
	assert.Equal(t, 1, Run(t.Context(), []string{"settings"}, h.env))
	assert.Contains(t, h.errOut.String(), "no tty")
	h2 := newHarness()
	withConfig(t, h2, "")
	assert.Equal(t, 2, Run(t.Context(), []string{"settings", "extra"}, h2.env))
	assert.Contains(t, h2.errOut.String(), "usage")
}
