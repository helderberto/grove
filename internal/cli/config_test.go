package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/config"
	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
)

func withConfig(t *testing.T, h *harness, body string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := config.Path()
	if err != nil {
		t.Fatal(err)
	}
	h.env.ConfigPath = path
	if body == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestConfigPath(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "")
	if code := Run(t.Context(), []string{"config", "path"}, h.env); code != 0 || strings.TrimSpace(h.out.String()) != h.env.ConfigPath {
		t.Errorf("code %d out %q want %q", code, h.out.String(), h.env.ConfigPath)
	}
}

func TestConfigInit(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "")
	if code := Run(t.Context(), []string{"config", "init"}, h.env); code != 0 {
		t.Fatalf("code %d: %s", code, h.errOut.String())
	}
	if !strings.Contains(h.out.String(), h.env.ConfigPath) {
		t.Errorf("out %q", h.out.String())
	}
	if _, err := os.Stat(h.env.ConfigPath); err != nil {
		t.Fatal(err)
	}
	if code := Run(t.Context(), []string{"config", "init"}, h.env); code != 1 || !strings.Contains(h.errOut.String(), "exists") {
		t.Errorf("second init: code %d err %q", code, h.errOut.String())
	}
}

func TestConfigUnknownSubcommand(t *testing.T) {
	for _, args := range [][]string{{"config"}, {"config", "nope"}} {
		h := newHarness()
		if code := Run(t.Context(), args, h.env); code != 2 {
			t.Errorf("%v: code %d", args, code)
		}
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
		if code := Run(t.Context(), []string{"ls"}, h.env); code != 2 || !strings.Contains(h.errOut.String(), c.want) {
			t.Errorf("%q: code %d err %q", c.body, code, h.errOut.String())
		}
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
			if code := Run(t.Context(), c.args, h.env); code != 0 {
				t.Fatalf("code %d: %s", code, h.errOut.String())
			}
			if got := len(strings.Split(strings.TrimSpace(h.out.String()), "\n")); got != c.want {
				t.Errorf("rows %d want %d", got, c.want)
			}
		})
	}
}

func TestPickerShowGoneFromConfig(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	withConfig(t, h, "show_gone = true\n")
	Run(t.Context(), nil, h.env)
	if !h.picked.opts.ShowGone {
		t.Error("showGone should be true")
	}
}

func TestPickerGroupByRepoFromConfig(t *testing.T) {
	cases := []struct {
		body string
		want bool
	}{{"", false}, {"group_by_repo = true\n", true}}
	for _, c := range cases {
		h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
		withConfig(t, h, c.body)
		Run(t.Context(), nil, h.env)
		if h.picked.opts.GroupByRepo != c.want {
			t.Errorf("%q: got %v", c.body, h.picked.opts.GroupByRepo)
		}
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
		Run(t.Context(), nil, h.env)
		if h.picked.opts.Keymap != c.want {
			t.Errorf("%q: keymap %q", c.body, h.picked.opts.Keymap)
		}
	}
}

func TestSaveSettingsWritesConfig(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "# mine\nkeymap = \"default\"\n")
	if err := SaveSettings(h.env.ConfigPath)(ui.Settings{Theme: "nord", Keymap: "vim", ShowGone: true, GroupByRepo: true}); err != nil {
		t.Fatal(err)
	}
	got, err := config.Load(h.env.ConfigPath)
	if err != nil || !reflect.DeepEqual(got, config.Config{Theme: "nord", Keymap: "vim", ShowGone: true, GroupByRepo: true}) {
		t.Errorf("got %+v %v", got, err)
	}
}
