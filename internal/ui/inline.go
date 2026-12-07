package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	verticalMinHeight = 20
	previewLines      = 9
)

func (m Model) inlineLayout() layout {
	contentW := max(min(m.width, maxBoxWidth)-4, 0)
	bodyH := max(m.height-4, 0)
	if m.height < verticalMinHeight {
		return layout{contentW: contentW, listW: contentW, bodyH: bodyH}
	}
	return layout{contentW: contentW, listW: contentW, previewW: contentW, bodyH: bodyH - previewLines - 1, previewH: previewLines}
}

func (m Model) inlineBody(l layout) string {
	list := lipgloss.NewStyle().Width(l.listW).Height(l.bodyH).Render(m.renderList(l))
	if l.previewH == 0 {
		return list
	}
	preview := lipgloss.NewStyle().Width(l.previewW).Height(l.previewH).MaxHeight(l.previewH).Render(m.renderPreview(l.previewW))
	return strings.Join([]string{list, rule(l.contentW), preview}, "\n")
}
