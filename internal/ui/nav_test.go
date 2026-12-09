package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNavigation(t *testing.T) {
	m := newModel(Options{ShowGone: true})
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyDown}, tea.KeyMsg{Type: tea.KeyCtrlN})
	if m.cursor != 2 {
		t.Errorf("down: %d", m.cursor)
	}
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 2 {
		t.Errorf("clamp bottom: %d", m.cursor)
	}
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyUp}, tea.KeyMsg{Type: tea.KeyCtrlP})
	if m.cursor != 0 {
		t.Errorf("up: %d", m.cursor)
	}
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Errorf("clamp top: %d", m.cursor)
	}
}
