package cli

import (
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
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
			if code := Run(t.Context(), c.args, h.env); code != 0 {
				t.Fatalf("code %d: %s", code, h.errOut.String())
			}
			if got := h.picked.opts.Theme.Name; got != c.want {
				t.Errorf("theme %q want %q", got, c.want)
			}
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
			if code := Run(t.Context(), c.args, h.env); code != 2 {
				t.Errorf("code %d", code)
			}
			if h.picked.ran {
				t.Error("picker should not run")
			}
			for _, want := range []string{"neon", "branch", "catppuccin-latte", "one-dark"} {
				if !strings.Contains(h.errOut.String(), want) {
					t.Errorf("stderr missing %q: %q", want, h.errOut.String())
				}
			}
		})
	}
}

func TestThemesListsEveryTheme(t *testing.T) {
	h := newHarness()
	if code := Run(t.Context(), []string{"themes"}, h.env); code != 0 {
		t.Fatalf("code %d: %s", code, h.errOut.String())
	}
	lines := strings.Split(strings.TrimSuffix(h.out.String(), "\n"), "\n")
	names := ui.ThemeNames()
	if len(lines) != len(names) {
		t.Fatalf("got %d lines want %d:\n%s", len(lines), len(names), h.out.String())
	}
	for i, name := range names {
		if fields := strings.Fields(lines[i]); fields[0] != name || len(fields) < 2 {
			t.Errorf("line %d: %q", i, lines[i])
		}
	}
}
