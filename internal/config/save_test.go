package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSave(t *testing.T) {
	cases := []struct {
		name, body string
		cfg        Config
		want       string
	}{
		{
			name: "changes one key and keeps comments",
			body: "# mine\ntheme = \"branch\"\n\n# keys\nkeymap = \"default\" # modal later\nshow_gone = false\n",
			cfg:  Config{Theme: "nord", Keymap: "default"},
			want: "# mine\ntheme = \"nord\"\n\n# keys\nkeymap = \"default\" # modal later\nshow_gone = false\n",
		},
		{
			name: "leaves unchanged lines untouched",
			body: "theme=\"branch\"\n  keymap   =   \"default\"\n",
			cfg:  Config{Theme: "branch", Keymap: "vim", ShowGone: true},
			want: "theme=\"branch\"\nkeymap = \"vim\"\nshow_gone = true\n",
		},
		{
			name: "appends group_by_repo",
			body: "theme = \"branch\"\n",
			cfg:  Config{Theme: "branch", Keymap: "default", GroupByRepo: true},
			want: "theme = \"branch\"\ngroup_by_repo = true\n",
		},
		{
			name: "appends a key the file lacks",
			body: "# only comments",
			cfg:  Config{Theme: "dracula", Keymap: "default"},
			want: "# only comments\ntheme = \"dracula\"\n",
		},
		{
			name: "adds a top-level key above theme tables",
			body: "keymap = \"vim\"\n\n[themes.mine]\naccent = \"#FF0000\"\n",
			cfg:  Config{Theme: "mine", Keymap: "vim", Themes: map[string]map[string]string{"mine": {"accent": "#FF0000"}}},
			want: "keymap = \"vim\"\ntheme = \"mine\"\n\n[themes.mine]\naccent = \"#FF0000\"\n",
		},
		{
			name: "no change keeps the file",
			body: "# hi\nkeymap = \"vim\"\n",
			cfg:  Config{Theme: "branch", Keymap: "vim"},
			want: "# hi\nkeymap = \"vim\"\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, []byte(c.body), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := Save(path, c.cfg); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(path)
			if string(got) != c.want {
				t.Errorf("got\n%q\nwant\n%q", got, c.want)
			}
			if loaded, err := Load(path); err != nil || !reflect.DeepEqual(loaded, c.cfg) {
				t.Errorf("loaded %+v %v", loaded, err)
			}
		})
	}
}

func TestSaveCreatesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grove", "config.toml")
	want := Config{Theme: "nord", Keymap: "vim", ShowGone: true, GroupByRepo: true}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v %v", got, err)
	}
	body, _ := os.ReadFile(path)
	if !strings.HasPrefix(string(body), "# grove settings") {
		t.Errorf("want template comments: %q", body)
	}
}

func TestSaveRejectsBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("theme = \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, Default()); err == nil {
		t.Error("want error")
	}
}
