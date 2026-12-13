package ui

import tea "github.com/charmbracelet/bubbletea"

func (d Dash) openDiff() tea.Cmd {
	path := d.selectedPath()
	if d.diff == nil || path == "" || !d.hasTrackedChanges() {
		return nil
	}
	return tea.ExecProcess(d.diff(path), func(error) tea.Msg { return nil })
}

// An empty diff makes the pager quit at once, so v waits for changes git diff can show.
func (d Dash) hasTrackedChanges() bool {
	if d.git.path != d.selectedPath() || d.git.err != nil {
		return false
	}
	for _, f := range d.git.status.Files {
		if f.Code != "?" {
			return true
		}
	}
	return false
}
