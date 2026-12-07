package ui

import (
	"slices"
	"strings"
	"testing"
)

func TestCustomTheme(t *testing.T) {
	withAccentMatch := nord
	withAccentMatch.Name, withAccentMatch.Accent, withAccentMatch.AgentGrok = "mine", "#FF0000", "#00ff00"
	defaultBase := Branch
	defaultBase.Name = "mine"
	cases := []struct {
		name   string
		spec   map[string]string
		want   Theme
		errHas []string
	}{
		{name: "inherits default base", spec: map[string]string{}, want: defaultBase},
		{name: "overrides two roles", spec: map[string]string{"base": "nord", "accent": "#FF0000", "agent_grok": "#00ff00"}, want: withAccentMatch},
		{name: "invalid hex", spec: map[string]string{"accent": "#FF00"}, errHas: []string{"themes.mine.accent", "#FF00", "#RRGGBB"}},
		{name: "unknown role", spec: map[string]string{"glow": "#FF0000"}, errHas: []string{"themes.mine.glow", "bg", "agent_grok"}},
		{name: "unknown base", spec: map[string]string{"base": "neon"}, errHas: []string{"themes.mine.base", "neon", "branch"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := CustomTheme("mine", c.spec)
			if c.errHas == nil {
				if err != nil || got != c.want {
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

func TestWithCustom(t *testing.T) {
	mineNord := nord
	mineNord.Accent = "#FF0000"
	zed := Branch
	zed.Name = "zed"
	themes, clashes := WithCustom([]Theme{zed, mineNord})
	if !slices.Equal(clashes, []string{"nord"}) {
		t.Errorf("clashes %v", clashes)
	}
	got, err := Lookup(themes, "nord")
	if err != nil || got.Accent != "#FF0000" {
		t.Errorf("nord %+v %v", got, err)
	}
	var names []string
	for _, th := range themes {
		names = append(names, th.Name)
	}
	if want := append(slices.Clone(wantThemes), "zed"); !slices.Equal(names, want) {
		t.Errorf("names %v", names)
	}
	if _, err := Lookup(themes, "neon"); err == nil || !strings.Contains(err.Error(), "zed") {
		t.Errorf("lookup neon: %v", err)
	}
}
