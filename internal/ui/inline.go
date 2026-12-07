package ui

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
