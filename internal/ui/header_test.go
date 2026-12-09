package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
			assert.Equal(t, tt.want, headerText(tt.state, Branch))
		})
	}
}

func TestHeaderFollowsCtrlA(t *testing.T) {
	m := newModel(Options{})
	require.Contains(t, m.View(), "grove · 2 live · 1 gone (hidden) · all agents")
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyCtrlA})
	out := m.View()
	assert.Contains(t, out, "grove · 2 live · 1 gone · all agents")
	assert.NotContains(t, out, "(hidden)")
}
