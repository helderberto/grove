package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	maxBoxWidth  = 120
	maxBoxHeight = 32
	minListWidth = 20
	separator    = " │ "
)

type layout struct {
	contentW, listW, previewW, bodyH, previewH int
}

func (m Model) layout() layout {
	if m.inline {
		return m.inlineLayout()
	}
	boxW := min(m.width-2, maxBoxWidth)
	boxH := min(m.height-1, maxBoxHeight)
	contentW := max(boxW-4, 0)
	listW := max(contentW*2/5, minListWidth)
	listW = min(listW, contentW)
	previewW := max(contentW-listW-lipgloss.Width(separator), 0)
	return layout{contentW: contentW, listW: listW, previewW: previewW, bodyH: max(boxH-4, 0)}
}

func (m Model) View() string {
	l := m.layout()
	if m.quitting || l.contentW < 10 || l.bodyH < 1 {
		return ""
	}
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Accent).
		Padding(0, 1).
		Render(strings.Join([]string{m.promptLine(l.contentW), rule(l.contentW), m.body(l)}, "\n"))
	if m.inline {
		return box
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) body(l layout) string {
	if m.inline {
		return m.inlineBody(l)
	}
	sepRow := lipgloss.NewStyle().Foreground(BorderInactive).Render(separator)
	sepCol := strings.TrimSuffix(strings.Repeat(sepRow+"\n", l.bodyH), "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(l.listW).Height(l.bodyH).Render(m.renderList(l)),
		sepCol,
		lipgloss.NewStyle().Width(l.previewW).Height(l.bodyH).MaxHeight(l.bodyH).Render(m.renderPreview(l.previewW)),
	)
}

func rule(width int) string {
	return lipgloss.NewStyle().Foreground(BorderInactive).Render(strings.Repeat("─", width))
}

func (m Model) promptLine(width int) string {
	count := lipgloss.NewStyle().Foreground(Muted).Render(fmt.Sprintf("%d/%d", len(m.items), len(m.visible)))
	in := m.input
	in.Width = max(width-lipgloss.Width(count)-4, 1)
	gap := max(width-lipgloss.Width(in.View())-lipgloss.Width(count), 1)
	return in.View() + strings.Repeat(" ", gap) + count
}
