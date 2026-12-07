package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
			if got := overlay(c.bg, c.fg); got != c.want {
				t.Errorf("got %q want %q", got, c.want)
			}
		})
	}
}

func TestSettingsView(t *testing.T) {
	m, _ := press(newModel(Options{}), comma, down)
	out := m.View()
	for _, want := range []string{"Settings", "Theme", "Keymap", "default", "Show gone", "off", Themes()[1].Name, "⏎ apply", "esc cancel", "╭"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q\n%s", want, out)
		}
	}
	if w := lipgloss.Width(out); w > 100 {
		t.Errorf("width %d", w)
	}
}

func TestSettingsViewScrollsThemes(t *testing.T) {
	m := New(sample(), Options{})
	m, _ = press(m, tea.WindowSizeMsg{Width: 80, Height: 20}, comma, typed("G"))
	out := m.settingsOverlay()
	last := Themes()[len(Themes())-1].Name
	if !strings.Contains(out, last) || strings.Contains(out, " branch") {
		t.Errorf("want window at bottom\n%s", out)
	}
}

func TestSettingsSaveErrorShowsInFooter(t *testing.T) {
	save := func(Settings) error { return errors.New("disk full") }
	m, cmd := press(newModel(Options{Save: save}), comma, enter)
	m, _ = press(m, cmd())
	if out := m.footer(200); !strings.Contains(out, "disk full") {
		t.Errorf("footer %q", out)
	}
	if m, _ = press(m, down); strings.Contains(m.footer(200), "disk full") {
		t.Error("notice should clear on the next key")
	}
}
