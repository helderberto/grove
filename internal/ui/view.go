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
	footerKeys   = "enter resume · ctrl-a gone · ctrl-d/ctrl-u scroll · esc quit"
)

type layout struct {
	contentW, listW, previewW, bodyH int
}

func (m Model) layout() layout {
	boxW := min(m.width-2, maxBoxWidth)
	boxH := min(m.height-1, maxBoxHeight)
	contentW := max(boxW-4, 0)
	listW := max(contentW*2/5, minListWidth)
	listW = min(listW, contentW)
	previewW := max(contentW-listW-lipgloss.Width(separator), 0)
	return layout{contentW: contentW, listW: listW, previewW: previewW, bodyH: max(boxH-5, 0)}
}

func (m Model) View() string {
	l := m.layout()
	if l.contentW < 10 || l.bodyH < 1 {
		return ""
	}
	sepRow := lipgloss.NewStyle().Foreground(BorderInactive).Render(separator)
	sepCol := strings.TrimSuffix(strings.Repeat(sepRow+"\n", l.bodyH), "\n")
	body := lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(l.listW).Height(l.bodyH).Render(m.renderList(l)),
		sepCol,
		lipgloss.NewStyle().Width(l.previewW).Height(l.bodyH).MaxHeight(l.bodyH).Render(m.preview.View()),
	)
	rule := lipgloss.NewStyle().Foreground(BorderInactive).Render(strings.Repeat("─", l.contentW))
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Accent).
		Padding(0, 1).
		Render(strings.Join([]string{m.promptLine(l.contentW), rule, body, footer(l.contentW)}, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func footer(width int) string {
	return lipgloss.NewStyle().Foreground(Muted).Render(truncate(footerKeys, width))
}

func (m Model) promptLine(width int) string {
	count := lipgloss.NewStyle().Foreground(Muted).Render(fmt.Sprintf("%d/%d", len(m.items), len(m.visible)))
	in := m.input
	in.Width = max(width-lipgloss.Width(count)-4, 1)
	gap := max(width-lipgloss.Width(in.View())-lipgloss.Width(count), 1)
	return in.View() + strings.Repeat(" ", gap) + count
}
