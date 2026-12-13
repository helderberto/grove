package ui

import tea "github.com/charmbracelet/bubbletea"

func (d Dash) openDiff() tea.Cmd {
	path := d.selectedPath()
	if d.diff == nil || path == "" {
		return nil
	}
	return tea.ExecProcess(d.diff(path), func(error) tea.Msg { return nil })
}
