package ui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) handleVimKey(msg tea.KeyMsg) (Model, tea.Cmd, bool) {
	if m.helpOpen {
		return m.handleHelpKey(msg)
	}
	if m.filtering {
		if key.Matches(msg, m.vimKeys.Normal) {
			m.filtering = false
			m.input.Blur()
			return m, nil, true
		}
		if key.Matches(msg, m.keys.Help) || key.Matches(msg, m.keys.Settings) {
			return m, nil, false
		}
		return m.handleKey(msg)
	}
	pendingG := m.pendingG
	m.pendingG = false
	k := m.vimKeys
	switch {
	case key.Matches(msg, m.keys.Help):
		m.helpOpen = true
	case key.Matches(msg, m.keys.Settings):
		m.openSettings()
	case key.Matches(msg, k.Quit):
		m.quitting = true
		return m, tea.Quit, true
	case key.Matches(msg, k.Up):
		m.move(-1)
	case key.Matches(msg, k.Down):
		m.move(1)
	case key.Matches(msg, k.Top):
		if pendingG {
			m.move(-m.cursor)
		} else {
			m.pendingG = true
		}
	case key.Matches(msg, k.Bottom):
		m.move(len(m.items))
	case key.Matches(msg, k.Filter):
		m.filtering = true
		return m, m.input.Focus(), true
	default:
		next, cmd, _ := m.handleKey(msg)
		return next, cmd, true
	}
	return m, nil, true
}

func (m Model) modeLabel() string {
	if !m.vim {
		return ""
	}
	if m.filtering {
		return "FILTER"
	}
	return "NORMAL"
}
