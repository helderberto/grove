package ui

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
)

func TestOverlay(t *testing.T) {
	cases := []struct {
		name, bg, fg, want string
	}{
		{"centers", "aaaaa\nbbbbb\nccccc", "X", "aaaaa\nbbXbb\nccccc"},
		{"multi line", "aaaa\nbbbb\ncccc\ndddd", "XY\nZW", "aaaa\nbXYb\ncZWc\ndddd"},
		{"pads short lines", "aaaaa\nb\nccccc", "X", "aaaaa\nb X\nccccc"},
		{"too big shows popup alone", "ab", "XYZ", "XYZ"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, overlay(c.bg, c.fg))
		})
	}
}

func TestSettingsView(t *testing.T) {
	m, _ := press(newModel(Options{}), comma, down)
	out := m.View()
	for _, want := range []string{"Settings", "Theme", "Keymap", "default", "Show gone", "off", Themes()[1].Name, "⏎ apply", "esc cancel", "╭"} {
		assert.Contains(t, out, want)
	}
	assert.LessOrEqual(t, lipgloss.Width(out), 100)
}

func TestSettingsViewScrollsThemes(t *testing.T) {
	m := New(sample(), Options{})
	m, _ = press(m, tea.WindowSizeMsg{Width: 80, Height: 20}, comma, typed("G"))
	out := m.settingsOverlay()
	last := Themes()[len(Themes())-1].Name
	assert.Contains(t, out, last, "want window at bottom")
	assert.NotContains(t, out, " branch", "want window at bottom")
}

func TestSettingsSaveErrorShowsInFooter(t *testing.T) {
	save := func(Settings) error { return errors.New("disk full") }
	m, cmd := press(newModel(Options{Save: save}), comma, enter)
	m, _ = press(m, cmd())
	assert.Contains(t, m.footer(200), "disk full")
	m, _ = press(m, down)
	assert.NotContains(t, m.footer(200), "disk full", "notice should clear on the next key")
}
