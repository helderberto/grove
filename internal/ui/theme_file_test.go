package ui

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/helderberto/grove/themes"
)

const validThemeFile = `source = "https://example.com/palette"
variant = "dark"

bg = "#000000"
panel = "#111111"
border = "#222222"
selection = "#333333"
text = "#FFFFFF"
muted = "#AAAAAA"
accent = "#FF6A3D"
match = "#FFD166"
live = "#4CC38A"
stale = "#F2A93B"
gone = "#AAAAAA"
agent_claude = "#D99A6C"
agent_codex = "#7FA8D9"
agent_copilot = "#6CC4C0"
agent_gemini = "#D98BB8"
agent_grok = "#A99BD9"
`

func TestThemeFromFile(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, body, errHas string
	}{
		{name: "valid", body: validThemeFile},
		{name: "missing role", body: strings.Replace(validThemeFile, "agent_grok = \"#A99BD9\"\n", "", 1), errHas: "agent_grok: missing"},
		{name: "unknown key", body: validThemeFile + "glow = \"#FFFFFF\"\n", errHas: "glow: unknown key"},
		{name: "bad hex", body: strings.Replace(validThemeFile, "#4CC38A", "green", 1), errHas: "live: invalid hex"},
		{name: "missing source", body: strings.Replace(validThemeFile, "source = \"https://example.com/palette\"\n", "", 1), errHas: "source: missing"},
		{name: "source not https", body: strings.Replace(validThemeFile, "https://", "http://", 1), errHas: "source: want an https URL"},
		{name: "missing variant", body: strings.Replace(validThemeFile, "variant = \"dark\"\n", "", 1), errHas: "mine.toml: variant: missing"},
		{name: "bad variant", body: strings.Replace(validThemeFile, "\"dark\"", "\"dim\"", 1), errHas: "mine.toml: variant: want dark or light, got \"dim\""},
		{name: "not toml", body: "bg = ", errHas: "mine.toml"},
		{name: "not a string", body: validThemeFile + "extra = 1\n", errHas: "mine.toml"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			th, err := themeFromFile("mine", []byte(c.body))
			if c.errHas != "" {
				require.ErrorContains(t, err, c.errHas)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "mine", th.Name)
			assert.Equal(t, "dark", th.Variant)
			assert.EqualValues(t, "#000000", th.Bg)
			assert.EqualValues(t, "#A99BD9", th.AgentGrok)
		})
	}
}

func TestThemeFilesAreNamedInKebabCase(t *testing.T) {
	t.Parallel()
	kebab := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*\.toml$`)
	names, err := fs.Glob(themes.Files, "*")
	require.NoError(t, err)
	require.NotEmpty(t, names)
	for _, n := range names {
		assert.Regexp(t, kebab, n)
		assert.NotEqual(t, "branch.toml", n, "branch is the built-in default")
	}
}

func TestThemesListBranchFirstThenFilesByName(t *testing.T) {
	t.Parallel()
	names := ThemeNames()
	require.NotEmpty(t, names)
	assert.Equal(t, "branch", names[0])
	assert.IsIncreasing(t, names[1:])
}

func TestThemesReturnsACopy(t *testing.T) {
	t.Parallel()
	a := Themes()
	a[0].Name = "changed"
	assert.Equal(t, "branch", Themes()[0].Name)
}

func nordTheme(t *testing.T) Theme {
	t.Helper()
	th, err := ThemeByName("nord")
	require.NoError(t, err)
	return th
}

func TestBuiltinVariantMatchesBackground(t *testing.T) {
	t.Parallel()
	for _, th := range Themes() {
		t.Run(th.Name, func(t *testing.T) {
			t.Parallel()
			want := "dark"
			if luminance(t, th.Bg) > 0.4 {
				want = "light"
			}
			assert.Equal(t, want, th.Variant)
		})
	}
}
