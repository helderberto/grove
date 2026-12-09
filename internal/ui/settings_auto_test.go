package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func autoLatte(t *testing.T) func() Theme {
	t.Helper()
	th, err := ThemeByName("catppuccin-latte")
	require.NoError(t, err)
	th.Name = AutoTheme
	return func() Theme { return th }
}

func TestSettingsPopupListsAutoFirst(t *testing.T) {
	t.Parallel()
	latte := autoLatte(t)
	cases := []struct {
		name  string
		theme Theme
		keys  int
		want  string
	}{
		{"auto current stays on auto", latte(), 0, "auto"},
		{"down from auto reaches first built-in", latte(), 1, Themes()[0].Name},
		{"built-in current keeps its row", Branch, 0, "branch"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			m := newModel(Options{Theme: c.theme, Auto: latte})
			msgs := []tea.Msg{comma}
			for range c.keys {
				msgs = append(msgs, down)
			}
			m, _ = press(m, msgs...)
			assert.Equal(t, c.want, m.theme.Name)
		})
	}
}

func TestSettingsPopupPreviewsResolvedColorsForAuto(t *testing.T) {
	t.Parallel()
	latte := autoLatte(t)
	m, _ := press(newModel(Options{Auto: latte}), comma, up)
	assert.Equal(t, "auto", m.theme.Name)
	assert.Equal(t, latte().Accent, m.theme.Accent)
}

func TestSettingsPopupApplySavesAuto(t *testing.T) {
	t.Parallel()
	var got Settings
	save := func(s Settings) error { got = s; return nil }
	m := newModel(Options{Auto: autoLatte(t), Save: save})
	_, cmd := press(m, comma, up, enter)
	require.NotNil(t, cmd)
	cmd()
	assert.Equal(t, "auto", got.Theme)
}

func TestSettingsPopupWithoutAutoKeepsBuiltIns(t *testing.T) {
	t.Parallel()
	m, _ := press(newModel(Options{}), comma, up)
	assert.Equal(t, Themes()[0].Name, m.theme.Name)
}

func TestSettingsAppStartsOnAuto(t *testing.T) {
	t.Parallel()
	latte := autoLatte(t)
	a := NewSettingsApp(Settings{Theme: "auto", Keymap: "default"}, SettingsOptions{Theme: Branch, Height: 15, Auto: latte})
	next, _ := a.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	view := next.(SettingsApp).View()
	done, _ := pressSettings(next.(SettingsApp), enter)
	s, ok := done.Result()
	require.True(t, ok)
	assert.Equal(t, "auto", s.Theme)
	assert.Contains(t, view, "auto")
}
