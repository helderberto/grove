package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/config"
	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func withConfig(t *testing.T, h *harness, body string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := config.Path()
	require.NoError(t, err)
	h.env.ConfigPath = path
	if body == "" {
		return
	}
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
}

func TestConfigPath(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "")
	assert.Equal(t, 0, Run(t.Context(), []string{"config", "path"}, h.env))
	assert.Equal(t, h.env.ConfigPath, strings.TrimSpace(h.out.String()))
}

func TestConfigInit(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "")
	require.Equal(t, 0, Run(t.Context(), []string{"config", "init"}, h.env), h.errOut.String())
	assert.Contains(t, h.out.String(), h.env.ConfigPath)
	_, err := os.Stat(h.env.ConfigPath)
	require.NoError(t, err)
	assert.Equal(t, 1, Run(t.Context(), []string{"config", "init"}, h.env), "second init")
	assert.Contains(t, h.errOut.String(), "exists")
}

func TestConfigUnknownSubcommand(t *testing.T) {
	for _, args := range [][]string{{"config"}, {"config", "nope"}} {
		h := newHarness()
		assert.Equal(t, 2, Run(t.Context(), args, h.env), "%v", args)
	}
}

func TestInvalidConfigExits2(t *testing.T) {
	cases := []struct{ body, want string }{
		{"colour = 1\n", "colour"},
		{"keymap = \"emacs\"\n", "default, vim"},
	}
	for _, c := range cases {
		h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
		withConfig(t, h, c.body)
		assert.Equal(t, 2, Run(t.Context(), []string{"ls"}, h.env), "%q", c.body)
		assert.Contains(t, h.errOut.String(), c.want, "%q", c.body)
	}
}

func TestShowGonePrecedence(t *testing.T) {
	cases := []struct {
		name, body string
		args       []string
		want       int
	}{
		{"default", "", []string{"ls"}, 1},
		{"config", "show_gone = true\n", []string{"ls"}, 2},
		{"flag", "", []string{"ls", "--all"}, 2},
		{"flag overrides config", "show_gone = true\n", []string{"ls", "--all=false"}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(fakeAgent{name: "claude", list: []session.Session{gone, live}})
			withConfig(t, h, c.body)
			require.Equal(t, 0, Run(t.Context(), c.args, h.env), h.errOut.String())
			assert.Len(t, strings.Split(strings.TrimSpace(h.out.String()), "\n"), c.want)
		})
	}
}

func TestPickerShowGoneFromConfig(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	withConfig(t, h, "show_gone = true\n")
	require.Equal(t, 0, Run(t.Context(), nil, h.env), h.errOut.String())
	assert.True(t, h.picked.opts.ShowGone)
}

func TestPickerGroupByRepoFromConfig(t *testing.T) {
	cases := []struct {
		body string
		want bool
	}{{"", false}, {"group_by_repo = true\n", true}}
	for _, c := range cases {
		h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
		withConfig(t, h, c.body)
		require.Equal(t, 0, Run(t.Context(), nil, h.env), h.errOut.String())
		assert.Equal(t, c.want, h.picked.opts.GroupByRepo, "%q", c.body)
	}
}

func TestPickerKeymapFromConfig(t *testing.T) {
	cases := []struct{ body, want string }{
		{"", "default"},
		{"keymap = \"vim\"\n", "vim"},
	}
	for _, c := range cases {
		h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
		withConfig(t, h, c.body)
		require.Equal(t, 0, Run(t.Context(), nil, h.env), h.errOut.String())
		assert.Equal(t, c.want, h.picked.opts.Keymap, "%q", c.body)
	}
}

func TestSaveSettingsWritesConfig(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "# mine\nkeymap = \"default\"\n")
	require.NoError(t, SaveSettings(h.env.ConfigPath)(ui.Settings{Theme: "nord", Keymap: "vim", ShowGone: true, GroupByRepo: true}))
	got, err := config.Load(h.env.ConfigPath)
	require.NoError(t, err)
	want := config.Default()
	want.Theme, want.Keymap, want.ShowGone, want.GroupByRepo = "nord", "vim", true, true
	assert.Equal(t, want, got)
}
