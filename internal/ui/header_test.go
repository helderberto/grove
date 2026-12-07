package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestHeaderText(t *testing.T) {
	tests := []struct {
		name  string
		state headerState
		want  string
	}{
		{"no sessions", headerState{}, "grove · 0 live · 0 gone · all agents"},
		{"only live", headerState{Live: 2}, "grove · 2 live · 0 gone · all agents"},
		{"live and gone hidden", headerState{Live: 2, Gone: 1}, "grove · 2 live · 1 gone (hidden) · all agents"},
		{"live and gone shown", headerState{Live: 2, Gone: 1, ShowGone: true}, "grove · 2 live · 1 gone · all agents"},
		{"agent filter", headerState{Live: 1, Agent: "claude"}, "grove · 1 live · 0 gone · claude"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := headerText(tt.state, Branch); got != tt.want {
				t.Errorf("got %q want %q", got, tt.want)
			}
		})
	}
}

func TestHeaderFollowsCtrlA(t *testing.T) {
	m := newModel(Options{})
	if out := m.View(); !strings.Contains(out, "grove · 2 live · 1 gone (hidden) · all agents") {
		t.Fatalf("hidden:\n%s", out)
	}
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyCtrlA})
	out := m.View()
	if !strings.Contains(out, "grove · 2 live · 1 gone · all agents") || strings.Contains(out, "(hidden)") {
		t.Errorf("shown:\n%s", out)
	}
}
