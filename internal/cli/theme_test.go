package cli

import (
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThemePrecedence(t *testing.T) {
	cases := []struct {
		name, body string
		args       []string
		want       string
	}{
		{"default", "", nil, "branch"},
		{"config", "theme = \"dracula\"\n", nil, "dracula"},
		{"flag", "", []string{"--theme", "nord"}, "nord"},
		{"flag overrides config", "theme = \"dracula\"\n", []string{"--theme", "kanagawa"}, "kanagawa"},
		{"flag overrides bad config", "theme = \"neon\"\n", []string{"--theme", "nord"}, "nord"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
			withConfig(t, h, c.body)
			require.Equal(t, 0, Run(t.Context(), c.args, h.env), h.errOut.String())
			assert.Equal(t, c.want, h.picked.opts.Theme.Name)
		})
	}
}

func TestUnknownThemeExits2(t *testing.T) {
	cases := []struct {
		name, body string
		args       []string
	}{
		{"flag", "", []string{"--theme", "neon"}},
		{"config", "theme = \"neon\"\n", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
			withConfig(t, h, c.body)
			assert.Equal(t, 2, Run(t.Context(), c.args, h.env))
			assert.False(t, h.picked.ran, "picker should not run")
			for _, want := range []string{"neon", "branch", "catppuccin-latte", "one-dark"} {
				assert.Contains(t, h.errOut.String(), want)
			}
		})
	}
}

func TestThemesListsEveryTheme(t *testing.T) {
	h := newHarness()
	require.Equal(t, 0, Run(t.Context(), []string{"themes"}, h.env), h.errOut.String())
	lines := strings.Split(strings.TrimSuffix(h.out.String(), "\n"), "\n")
	names := append([]string{"auto"}, ui.ThemeNames()...)
	require.Len(t, lines, len(names), h.out.String())
	for i, name := range names {
		fields := strings.Fields(lines[i])
		require.GreaterOrEqual(t, len(fields), 2, "line %d: %q", i, lines[i])
		assert.Equal(t, name, fields[0], "line %d: %q", i, lines[i])
		if i > 0 {
			th, err := ui.ThemeByName(name)
			require.NoError(t, err)
			assert.Equal(t, th.Variant, fields[1], "line %d: %q", i, lines[i])
		}
	}
}
