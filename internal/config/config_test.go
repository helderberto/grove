package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	if got, err := Path(); err != nil || got != "/xdg/grove/config.toml" {
		t.Errorf("xdg: %q %v", got, err)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/u")
	if got, err := Path(); err != nil || got != "/home/u/.config/grove/config.toml" {
		t.Errorf("home: %q %v", got, err)
	}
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
		{name: "bad type", body: "show_gone = \"yes\"\n", errHas: []string{"show_gone"}},
		{name: "custom theme", body: "[themes.mine]\nbase = \"nord\"\naccent = \"#FF0000\"\n", want: Config{Theme: "branch", Keymap: "default", Themes: map[string]map[string]string{"mine": {"base": "nord", "accent": "#FF0000"}}}},
		{name: "custom theme bad type", body: "[themes.mine]\naccent = 1\n", errHas: []string{"accent"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, []byte(c.body), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := Load(path)
			if c.errHas == nil {
				if err != nil || !reflect.DeepEqual(got, c.want) {
					t.Errorf("got %+v %v want %+v", got, err, c.want)
				}
				return
			}
			if err == nil {
				t.Fatalf("want error, got %+v", got)
			}
			for _, s := range c.errHas {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("error %q missing %q", err, s)
				}
			}
		})
	}
}

func TestLoadMissingFileIsDefault(t *testing.T) {
	got, err := Load(filepath.Join(t.TempDir(), "nope.toml"))
	if err != nil || !reflect.DeepEqual(got, Default()) {
		t.Errorf("got %+v %v", got, err)
	}
	if !reflect.DeepEqual(Default(), Config{Theme: "branch", Keymap: "default"}) {
		t.Errorf("default %+v", Default())
	}
}
