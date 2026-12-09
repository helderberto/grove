package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
)

func TestFooterReflectsState(t *testing.T) {
	cases := []struct {
		name    string
		msgs    []tea.Msg
		want    []string
		notWant []string
	}{
		{"with results", nil, []string{"⏎ resume", "↑ up", "↓ down", "ctrl+a show gone", "ctrl+d preview down", "ctrl+u preview up", "esc quit", "? help", ", settings"}, nil},
		{"zero results", []tea.Msg{typed("zzzzz")}, []string{"esc quit"}, []string{"resume", "↑ up", "↓ down", "ctrl+d", "ctrl+u", "? help", ", settings"}},
		{"gone shown", []tea.Msg{tea.KeyMsg{Type: tea.KeyCtrlA}}, []string{"ctrl+a hide gone"}, []string{"show gone"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, _ := press(newModel(Options{}), c.msgs...)
			out := m.footer(200)
			for _, w := range c.want {
				assert.Contains(t, out, w)
			}
			for _, w := range c.notWant {
				assert.NotContains(t, out, w)
			}
		})
	}
}

func TestFooterTruncates(t *testing.T) {
	m := newModel(Options{})
	for _, width := range []int{96, 60, 30, 12} {
		out := m.footer(width)
		assert.LessOrEqual(t, lipgloss.Width(out), width, "width %d: %q", width, out)
		assert.NotContains(t, out, "\n", "width %d", width)
	}
	assert.True(t, strings.HasSuffix(m.footer(30), "…"), "want ellipsis")
}

func TestViewShowsFooter(t *testing.T) {
	m := New(sample(), Options{})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 60, Height: 14})
	assert.Contains(t, next.(Model).View(), "⏎ resume")
}
