package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
				if !strings.Contains(out, w) {
					t.Errorf("missing %q in %q", w, out)
				}
			}
			for _, w := range c.notWant {
				if strings.Contains(out, w) {
					t.Errorf("unexpected %q in %q", w, out)
				}
			}
		})
	}
}

func TestFooterTruncates(t *testing.T) {
	m := newModel(Options{})
	for _, width := range []int{96, 60, 30, 12} {
		out := m.footer(width)
		if w := lipgloss.Width(out); w > width || strings.Contains(out, "\n") {
			t.Errorf("width %d: got %d %q", width, w, out)
		}
	}
	if out := m.footer(30); !strings.HasSuffix(out, "…") {
		t.Errorf("want ellipsis: %q", out)
	}
}

func TestViewShowsFooter(t *testing.T) {
	m := New(sample(), Options{})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 60, Height: 14})
	if out := next.(Model).View(); !strings.Contains(out, "⏎ resume") {
		t.Errorf("view:\n%s", out)
	}
}
