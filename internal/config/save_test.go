package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
			require.NoError(t, os.WriteFile(path, []byte(c.body), 0o600))
			require.NoError(t, Save(path, c.cfg))
			got, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, c.want, string(got))
			loaded, err := Load(path)
			require.NoError(t, err)
			assert.Equal(t, withDefaultPair(c.cfg), loaded)
		})
	}
}

func TestSaveCreatesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grove", "config.toml")
	want := Config{Theme: "nord", Keymap: "vim", ShowGone: true, GroupByRepo: true}
	require.NoError(t, Save(path, want))
	got, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, withDefaultPair(want), got)
	body, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(body), "# grove settings"), "want template comments")
}

func TestSaveRejectsBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(path, []byte("theme = \n"), 0o600))
	assert.Error(t, Save(path, Default()))
}
