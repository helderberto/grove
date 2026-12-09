package cli

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
)

func TestCustomThemePicked(t *testing.T) {
	cases := []struct {
		name, body       string
		args             []string
		wantName         string
		wantAccent, wBg  lipgloss.Color
		warnHas, warnNot string
	}{
		{name: "inherits base", body: "theme = \"mine\"\n[themes.mine]\nbase = \"nord\"\naccent = \"#FF0000\"\n", wantName: "mine", wantAccent: "#FF0000", wBg: "#2E3440", warnNot: "overrides"},
		{name: "via flag", body: "[themes.mine]\naccent = \"#FF0000\"\n", args: []string{"--theme", "mine"}, wantName: "mine", wantAccent: "#FF0000", wBg: ui.Branch.Bg, warnNot: "overrides"},
		{name: "clash with built-in wins and warns", body: "theme = \"nord\"\n[themes.nord]\naccent = \"#FF0000\"\n", wantName: "nord", wantAccent: "#FF0000", wBg: ui.Branch.Bg, warnHas: "custom theme \"nord\" overrides the built-in one"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
			withConfig(t, h, c.body)
			if code := Run(t.Context(), c.args, h.env); code != 0 {
				t.Fatalf("code %d: %s", code, h.errOut.String())
			}
			got := h.picked.opts.Theme
			if got.Name != c.wantName || got.Accent != c.wantAccent || got.Bg != c.wBg {
				t.Errorf("theme %+v", got)
			}
			if c.warnHas != "" && !strings.Contains(h.errOut.String(), c.warnHas) {
				t.Errorf("stderr %q missing %q", h.errOut.String(), c.warnHas)
			}
			if c.warnNot != "" && strings.Contains(h.errOut.String(), c.warnNot) {
				t.Errorf("unexpected warning %q", h.errOut.String())
			}
		})
	}
}

func TestInvalidCustomThemeExits2(t *testing.T) {
	cases := []struct {
		name, body string
		args       []string
		errHas     string
	}{
		{"invalid hex", "[themes.mine]\naccent = \"red\"\n", nil, "themes.mine.accent"},
		{"unknown role", "[themes.mine]\nglow = \"#FF0000\"\n", nil, "themes.mine.glow"},
		{"themes command", "[themes.mine]\nglow = \"#FF0000\"\n", []string{"themes"}, "themes.mine.glow"},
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
			for _, want := range []string{c.errHas, h.env.ConfigPath} {
				if !strings.Contains(h.errOut.String(), want) {
					t.Errorf("stderr %q missing %q", h.errOut.String(), want)
				}
			}
		})
	}
}

func TestThemesListsCustomThemes(t *testing.T) {
	h := newHarness()
	withConfig(t, h, "[themes.zed]\naccent = \"#FF0000\"\n[themes.mine]\nbase = \"nord\"\n[themes.nord]\naccent = \"#FF0000\"\n")
	if code := Run(t.Context(), []string{"themes"}, h.env); code != 0 {
		t.Fatalf("code %d: %s", code, h.errOut.String())
	}
	lines := strings.Split(strings.TrimSuffix(h.out.String(), "\n"), "\n")
	want := append(ui.ThemeNames(), "mine", "zed")
	if len(lines) != len(want) {
		t.Fatalf("got %d lines want %d:\n%s", len(lines), len(want), h.out.String())
	}
	for i, name := range want {
		if fields := strings.Fields(lines[i]); fields[0] != name {
			t.Errorf("line %d: %q", i, lines[i])
		}
	}
	if !strings.Contains(h.errOut.String(), "\"nord\" overrides") {
		t.Errorf("stderr %q", h.errOut.String())
	}
}
