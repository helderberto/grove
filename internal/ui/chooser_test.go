package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newChooser(opts ChooserOptions) Chooser {
	if opts.Themes == nil {
		opts.Themes = Themes()
	}
	c := NewChooser(opts)
	next, _ := c.Update(tea.WindowSizeMsg{Width: 100, Height: 15})
	return next.(Chooser)
}

func pressChooser(c Chooser, msgs ...tea.Msg) (Chooser, tea.Cmd) {
	var cmd tea.Cmd
	for _, msg := range msgs {
		var next tea.Model
		next, cmd = c.Update(msg)
		c = next.(Chooser)
	}
	return c, cmd
}

var (
	ctrlN = tea.KeyMsg{Type: tea.KeyCtrlN}
	ctrlP = tea.KeyMsg{Type: tea.KeyCtrlP}
)

func highlighted(t *testing.T, c Chooser) string {
	t.Helper()
	require.NotEmpty(t, c.shown)
	return c.shown[c.cursor].theme.Name
}

func TestChooserStartsOnCurrent(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, current, want string }{
		{"known", "nord", "nord"},
		{"unknown", "neon", Themes()[0].Name},
		{"empty", "", Themes()[0].Name},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, c.want, highlighted(t, newChooser(ChooserOptions{Current: c.current})))
		})
	}
}

func TestChooserMoves(t *testing.T) {
	t.Parallel()
	themes := Themes()
	last := themes[len(themes)-1].Name
	cases := []struct {
		name   string
		keymap string
		msgs   []tea.Msg
		want   string
	}{
		{"down", "", []tea.Msg{down}, themes[1].Name},
		{"ctrl+n", "", []tea.Msg{ctrlN, ctrlN}, themes[2].Name},
		{"up clamps", "", []tea.Msg{up}, themes[0].Name},
		{"ctrl+p", "", []tea.Msg{down, down, ctrlP}, themes[1].Name},
		{"down clamps", "", repeat(down, len(themes)+3), last},
		{"j types in default keymap", "", []tea.Msg{typed("j")}, ""},
		{"vim j", "vim", []tea.Msg{typed("j")}, themes[1].Name},
		{"vim k", "vim", []tea.Msg{typed("j"), typed("j"), typed("k")}, themes[1].Name},
		{"vim arrows", "vim", []tea.Msg{down}, themes[1].Name},
		{"vim j types while filtering", "vim", []tea.Msg{typed("/"), typed("j")}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, _ := pressChooser(newChooser(ChooserOptions{Keymap: c.keymap}), c.msgs...)
			if c.want == "" {
				assert.Empty(t, got.shown, "j matches no theme name")
				return
			}
			assert.Equal(t, c.want, highlighted(t, got))
		})
	}
}

func repeat(msg tea.Msg, n int) []tea.Msg {
	out := make([]tea.Msg, n)
	for i := range out {
		out[i] = msg
	}
	return out
}

func TestChooserFilters(t *testing.T) {
	c, _ := pressChooser(newChooser(ChooserOptions{}), typed("n"), typed("o"), typed("r"))
	require.NotEmpty(t, c.shown)
	assert.Equal(t, "nord", c.shown[0].theme.Name)
	assert.NotEmpty(t, c.shown[0].idx, "match positions for highlight")
	assert.Less(t, len(c.shown), len(Themes()))
	c, _ = pressChooser(c, typed("zzzz"))
	assert.Empty(t, c.shown)
	assert.Contains(t, c.View(), "no matches")
}

func TestChooserFilterResetsCursor(t *testing.T) {
	c, _ := pressChooser(newChooser(ChooserOptions{Current: "nord"}), typed("a"))
	assert.Zero(t, c.cursor)
}

func TestChooserEnterChooses(t *testing.T) {
	c, cmd := pressChooser(newChooser(ChooserOptions{}), down, down, enter)
	name, ok := c.Chosen()
	assert.True(t, ok)
	assert.Equal(t, Themes()[2].Name, name)
	assert.True(t, isQuit(cmd))
	assert.Empty(t, c.View())
}

func TestChooserEnterWithoutMatchesDoes(t *testing.T) {
	c, cmd := pressChooser(newChooser(ChooserOptions{}), typed("zzzz"), enter)
	_, ok := c.Chosen()
	assert.False(t, ok)
	assert.False(t, isQuit(cmd))
}

func TestChooserCancel(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		keymap string
		msgs   []tea.Msg
	}{
		{"esc", "", []tea.Msg{esc}},
		{"ctrl+c", "", []tea.Msg{tea.KeyMsg{Type: tea.KeyCtrlC}}},
		{"vim q", "vim", []tea.Msg{typed("q")}},
		{"vim esc in normal", "vim", []tea.Msg{esc}},
		{"vim ctrl+c while filtering", "vim", []tea.Msg{typed("/"), tea.KeyMsg{Type: tea.KeyCtrlC}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, cmd := pressChooser(newChooser(ChooserOptions{Keymap: c.keymap}), append([]tea.Msg{down}, c.msgs...)...)
			_, ok := got.Chosen()
			assert.False(t, ok)
			assert.True(t, isQuit(cmd))
		})
	}
}

func TestChooserVimEscLeavesFilter(t *testing.T) {
	c, cmd := pressChooser(newChooser(ChooserOptions{Keymap: "vim"}), typed("/"), typed("n"), esc)
	assert.False(t, isQuit(cmd), "first esc only leaves filter mode")
	c, _ = pressChooser(c, typed("j"))
	assert.Equal(t, "n", c.input.Value(), "j moves again instead of typing")
}

func TestChooserViewShowsPreviewInHighlightedTheme(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	nord := nordTheme(t)
	frame := Branch
	c := newChooser(ChooserOptions{Theme: frame, Current: "nord"})
	out := c.View()
	for _, role := range []lipgloss.Color{nord.Accent, nord.Match, nord.Live, nord.Gone, nord.AgentClaude, nord.AgentCodex, nord.AgentGrok} {
		assert.Contains(t, out, termenv.TrueColor.Color(string(role)).Sequence(false), "preview lacks %s", role)
	}
	assert.Contains(t, out, termenv.TrueColor.Color(string(nord.Bg)).Sequence(true), "preview background")
	assert.Contains(t, out, termenv.TrueColor.Color(string(frame.Accent)).Sequence(false), "frame uses the current theme")
	assert.Contains(t, out, "nord")
	assert.Contains(t, out, "●", "current marker")
}

func TestChooserViewFits(t *testing.T) {
	for _, size := range []struct{ w, h int }{{100, 15}, {60, 10}, {40, 7}} {
		c := NewChooser(ChooserOptions{Themes: Themes(), Height: size.h})
		next, _ := c.Update(tea.WindowSizeMsg{Width: size.w, Height: 50})
		out := next.(Chooser).View()
		assert.LessOrEqual(t, lipgloss.Height(out), size.h, "%dx%d", size.w, size.h)
		assert.LessOrEqual(t, lipgloss.Width(out), size.w, "%dx%d", size.w, size.h)
	}
}

func TestChooserViewBeforeSize(t *testing.T) {
	assert.Empty(t, NewChooser(ChooserOptions{Themes: Themes()}).View())
}

func TestChooserFiltersByVariant(t *testing.T) {
	t.Parallel()
	cases := []struct{ query, variant string }{{"light", VariantLight}, {"dark", VariantDark}}
	for _, c := range cases {
		t.Run(c.query, func(t *testing.T) {
			t.Parallel()
			got, _ := pressChooser(newChooser(ChooserOptions{}), typed(c.query))
			require.NotEmpty(t, got.shown)
			for _, m := range got.shown {
				assert.Equal(t, c.variant, m.theme.Variant, m.theme.Name)
			}
		})
	}
}

func TestChooserRowShowsVariant(t *testing.T) {
	t.Parallel()
	c := newChooser(ChooserOptions{Current: "solarized-light"})
	row := c.renderThemeRow(c.shown[c.cursor], true, chooserListW)
	assert.Regexp(t, `solarized-light\s+light`, ansi.Strip(row))
	assert.LessOrEqual(t, lipgloss.Width(row), chooserListW)
}

func TestChooserLongestRowFits(t *testing.T) {
	t.Parallel()
	c := newChooser(ChooserOptions{})
	for _, th := range Themes() {
		row := c.renderThemeRow(themeMatch{theme: th}, false, chooserListW)
		assert.Contains(t, ansi.Strip(row), th.Name)
		assert.Equal(t, chooserListW, lipgloss.Width(row), th.Name)
	}
}
