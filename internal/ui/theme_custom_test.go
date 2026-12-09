package ui

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomTheme(t *testing.T) {
	withAccentMatch := nordTheme(t)
	withAccentMatch.Name, withAccentMatch.Accent, withAccentMatch.AgentGrok = "mine", "#FF0000", "#00ff00"
	defaultBase := Branch
	defaultBase.Name = "mine"
	lightBranch := defaultBase
	lightBranch.Variant = "light"
	cases := []struct {
		name   string
		spec   map[string]string
		want   Theme
		errHas []string
	}{
		{name: "inherits default base", spec: map[string]string{}, want: defaultBase},
		{name: "overrides two roles", spec: map[string]string{"base": "nord", "accent": "#FF0000", "agent_grok": "#00ff00"}, want: withAccentMatch},
		{name: "inherits base variant", spec: map[string]string{"base": "solarized-light"}, want: solarizedLightAs("mine")},
		{name: "sets variant", spec: map[string]string{"variant": "light"}, want: lightBranch},
		{name: "invalid variant", spec: map[string]string{"variant": "dim"}, errHas: []string{"themes.mine.variant", "dim", "dark or light"}},
		{name: "invalid hex", spec: map[string]string{"accent": "#FF00"}, errHas: []string{"themes.mine.accent", "#FF00", "#RRGGBB"}},
		{name: "unknown role", spec: map[string]string{"glow": "#FF0000"}, errHas: []string{"themes.mine.glow", "bg", "agent_grok"}},
		{name: "unknown base", spec: map[string]string{"base": "neon"}, errHas: []string{"themes.mine.base", "neon", "branch"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := CustomTheme("mine", c.spec)
			if c.errHas == nil {
				require.NoError(t, err)
				assert.Equal(t, c.want, got)
				return
			}
			require.Error(t, err)
			for _, s := range c.errHas {
				assert.ErrorContains(t, err, s)
			}
		})
	}
}

func TestWithCustom(t *testing.T) {
	mineNord := nordTheme(t)
	mineNord.Accent = "#FF0000"
	zed := Branch
	zed.Name = "zed"
	themes, clashes := WithCustom([]Theme{zed, mineNord})
	assert.Equal(t, []string{"nord"}, clashes)
	got, err := Lookup(themes, "nord")
	require.NoError(t, err)
	assert.Equal(t, mineNord.Accent, got.Accent)
	var names []string
	for _, th := range themes {
		names = append(names, th.Name)
	}
	assert.Equal(t, append(slices.Clone(wantThemes), "zed"), names)
	_, err = Lookup(themes, "neon")
	require.Error(t, err)
	assert.ErrorContains(t, err, "zed")
}

func solarizedLightAs(name string) Theme {
	th, err := ThemeByName("solarized-light")
	if err != nil {
		panic(err)
	}
	th.Name = name
	return th
}
