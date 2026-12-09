package ui

import tea "github.com/charmbracelet/bubbletea"

const inlineChrome = 6

func (m Model) inlineLayout() layout {
	contentW := max(m.width-4, 0)
	bodyH := max(m.height-inlineChrome, 0)
	l := layout{mode: listOnly, contentW: contentW, listW: contentW, listH: bodyH}
	if m.height >= minVerticalHeight {
		l.mode = vertical
		l.previewW = contentW
		l.previewH = max(bodyH-1, 0) / 2
		l.listH = max(bodyH-1-l.previewH, 0)
	}
	return l
}

func runInline(m tea.Model) (tea.Model, error) {
	return tea.NewProgram(m, ProgramOptions(true)...).Run()
}

func RunChooser(c Chooser) (string, bool, error) {
	final, err := runInline(c)
	if err != nil {
		return "", false, err
	}
	name, ok := final.(Chooser).Chosen()
	return name, ok, nil
}
