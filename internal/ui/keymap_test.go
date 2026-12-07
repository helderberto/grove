package ui

import (
	"testing"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

func TestKeyMapMatches(t *testing.T) {
	k := newKeyMap()
	cases := []struct {
		name    string
		binding key.Binding
		keys    []tea.KeyType
	}{
		{"quit", k.Quit, []tea.KeyType{tea.KeyCtrlC, tea.KeyEsc}},
		{"resume", k.Resume, []tea.KeyType{tea.KeyEnter}},
		{"up", k.Up, []tea.KeyType{tea.KeyUp, tea.KeyCtrlP}},
		{"down", k.Down, []tea.KeyType{tea.KeyDown, tea.KeyCtrlN}},
		{"toggle gone", k.ToggleGone, []tea.KeyType{tea.KeyCtrlA}},
		{"scroll down", k.ScrollDown, []tea.KeyType{tea.KeyCtrlD}},
		{"scroll up", k.ScrollUp, []tea.KeyType{tea.KeyCtrlU}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, kt := range c.keys {
				if !key.Matches(tea.KeyMsg{Type: kt}, c.binding) {
					t.Errorf("%v does not match", kt)
				}
			}
			if c.binding.Help().Desc == "" {
				t.Error("missing help text")
			}
		})
	}
}

func TestVimKeyMapMatches(t *testing.T) {
	k := newVimKeyMap()
	runes := func(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
	cases := []struct {
		name    string
		binding key.Binding
		keys    []tea.KeyMsg
	}{
		{"down", k.Down, []tea.KeyMsg{runes("j"), {Type: tea.KeyDown}}},
		{"up", k.Up, []tea.KeyMsg{runes("k"), {Type: tea.KeyUp}}},
		{"top", k.Top, []tea.KeyMsg{runes("g")}},
		{"bottom", k.Bottom, []tea.KeyMsg{runes("G")}},
		{"filter", k.Filter, []tea.KeyMsg{runes("/"), runes("i")}},
		{"quit", k.Quit, []tea.KeyMsg{runes("q"), {Type: tea.KeyEsc}, {Type: tea.KeyCtrlC}}},
		{"normal", k.Normal, []tea.KeyMsg{{Type: tea.KeyEsc}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, msg := range c.keys {
				if !key.Matches(msg, c.binding) {
					t.Errorf("%v does not match", msg)
				}
			}
			if c.binding.Help().Desc == "" {
				t.Error("missing help text")
			}
		})
	}
}

func TestKeyMapHelp(t *testing.T) {
	k := newKeyMap()
	if !key.Matches(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")}, k.Help) || k.Help.Help() != (key.Help{Key: "?", Desc: "help"}) {
		t.Errorf("help binding %+v", k.Help.Help())
	}
}
