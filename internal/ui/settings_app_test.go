package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newSettingsApp(cur Settings) SettingsApp {
	a := NewSettingsApp(cur, SettingsOptions{Theme: Branch, Height: 15})
	next, _ := a.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	return next.(SettingsApp)
}

func pressSettings(a SettingsApp, msgs ...tea.Msg) (SettingsApp, tea.Cmd) {
	var cmd tea.Cmd
	for _, msg := range msgs {
		var next tea.Model
		next, cmd = a.Update(msg)
		a = next.(SettingsApp)
	}
	return a, cmd
}

func TestSettingsAppShowsPopupOpen(t *testing.T) {
	out := newSettingsApp(Settings{Theme: "branch", Keymap: "default"}).View()
	for _, want := range []string{"Settings", "Theme", "Keymap", "Show gone", "Group by repo"} {
		assert.Contains(t, out, want)
	}
}

func TestSettingsAppEnterSaves(t *testing.T) {
	t.Parallel()
	themes := Themes()
	cases := []struct {
		name string
		msgs []tea.Msg
		want Settings
	}{
		{"unchanged", []tea.Msg{enter}, Settings{Theme: "branch", Keymap: "default"}},
		{"theme", []tea.Msg{down, enter}, Settings{Theme: themes[1].Name, Keymap: "default"}},
		{"keymap", []tea.Msg{tab, space, enter}, Settings{Theme: "branch", Keymap: "vim"}},
		{"gone and group", []tea.Msg{tab, tab, space, tab, space, enter}, Settings{Theme: "branch", Keymap: "default", ShowGone: true, GroupByRepo: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			a, cmd := pressSettings(newSettingsApp(Settings{Theme: "branch", Keymap: "default"}), c.msgs...)
			got, saved := a.Result()
			require.True(t, saved)
			assert.Equal(t, c.want, got)
			assert.True(t, isQuit(cmd))
			assert.Empty(t, a.View())
		})
	}
}

func TestSettingsAppCancel(t *testing.T) {
	t.Parallel()
	for name, msg := range map[string]tea.Msg{"esc": esc, "ctrl+c": tea.KeyMsg{Type: tea.KeyCtrlC}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			cur := Settings{Theme: "branch", Keymap: "default"}
			a, cmd := pressSettings(newSettingsApp(cur), down, tab, space, msg)
			_, saved := a.Result()
			assert.False(t, saved)
			assert.True(t, isQuit(cmd))
		})
	}
}

func TestSettingsAppStartsFromCurrent(t *testing.T) {
	cur := Settings{Theme: "nord", Keymap: "vim", ShowGone: true, GroupByRepo: true}
	a, _ := pressSettings(newSettingsApp(cur), enter)
	got, saved := a.Result()
	require.True(t, saved)
	assert.Equal(t, cur, got)
}

func TestSettingsLabelsKeepAGapBeforeTheirValue(t *testing.T) {
	t.Parallel()
	out := newSettingsApp(Settings{Theme: "branch", Keymap: "default"}).View()
	assert.Regexp(t, `Group by repo\s+off`, out)
	assert.Regexp(t, `Show gone\s+off`, out)
}
