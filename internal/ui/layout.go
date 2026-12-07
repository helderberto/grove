package ui

import "github.com/charmbracelet/lipgloss"

type mode int

const (
	horizontal mode = iota
	vertical
	listOnly
)

const (
	minHorizontalWidth = 100
	minVerticalHeight  = 20
	minListWidth       = 20
	separator          = " │ "
)

type layout struct {
	mode                   mode
	contentW, listW, listH int
	previewW, previewH     int
}

func layoutFor(width, height int) mode {
	if width >= minHorizontalWidth {
		return horizontal
	}
	if height < minVerticalHeight {
		return listOnly
	}
	return vertical
}

func (m Model) layout() layout {
	if m.inline {
		return m.inlineLayout()
	}
	contentW := max(m.width*9/10-4, 0)
	bodyH := max(m.height*9/10-6, 0)
	l := layout{mode: layoutFor(m.width, m.height), contentW: contentW, listW: contentW, listH: bodyH}
	switch l.mode {
	case horizontal:
		l.listW = min(max(contentW*2/5, minListWidth), contentW)
		l.previewW = max(contentW-l.listW-lipgloss.Width(separator), 0)
		l.previewH = bodyH
	case vertical:
		l.previewW = contentW
		l.previewH = max(bodyH-1, 0) / 2
		l.listH = max(bodyH-1-l.previewH, 0)
	}
	return l
}
