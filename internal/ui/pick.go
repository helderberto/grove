package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/helderberto/grove/internal/session"
)

func Pick(m Model, opts ...tea.ProgramOption) (*session.Session, error) {
	final, err := tea.NewProgram(m, opts...).Run()
	if err != nil {
		return nil, err
	}
	return final.(Model).Chosen(), nil
}

func RunDash(d Dash, opts ...tea.ProgramOption) (Dash, error) {
	final, err := tea.NewProgram(d, opts...).Run()
	if err != nil {
		return d, err
	}
	return final.(Dash), nil
}

func ProgramOptions(inline bool) []tea.ProgramOption {
	if inline {
		return nil
	}
	return []tea.ProgramOption{tea.WithAltScreen()}
}
