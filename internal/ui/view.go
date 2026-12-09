package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	l := m.layout()
	if m.quitting || l.contentW < 10 || l.listH < 1 {
		return ""
	}
	rule := m.rule(l.contentW)
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Accent).
		Padding(0, 1).
		Render(strings.Join([]string{lipgloss.NewStyle().MaxWidth(l.contentW).Render(m.header()), m.promptLine(l.contentW), rule, m.body(l)}, "\n"))
	footer := lipgloss.NewStyle().PaddingLeft(2).Render(m.footer(l.contentW))
	picker := lipgloss.JoinVertical(lipgloss.Left, box, footer)
	if m.settings.open {
		picker = overlay(picker, m.settingsOverlay())
	}
	if m.helpOpen {
		picker = m.helpOverlay()
	}
	if m.inline {
		return picker
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, picker)
}

func (m Model) body(l layout) string {
	list := lipgloss.NewStyle().Width(l.listW).Height(l.listH).Render(m.renderList(l))
	if l.mode == listOnly {
		return list
	}
	preview := lipgloss.NewStyle().Width(l.previewW).Height(l.previewH).MaxHeight(l.previewH).Render(m.preview.View())
	if l.mode == vertical {
		return strings.Join([]string{list, m.rule(l.contentW), preview}, "\n")
	}
	sepRow := lipgloss.NewStyle().Foreground(m.theme.Border).Render(separator)
	sepCol := strings.TrimSuffix(strings.Repeat(sepRow+"\n", l.listH), "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top, list, sepCol, preview)
}

func (m Model) rule(width int) string {
	return lipgloss.NewStyle().Foreground(m.theme.Border).Render(strings.Repeat("─", width))
}

func (m Model) promptLine(width int) string {
	count := lipgloss.NewStyle().Foreground(m.theme.Muted).Render(fmt.Sprintf("%d/%d", m.sessionCount(), len(m.visible)))
	label := ""
	if mode := m.modeLabel(); mode != "" {
		label = lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true).Render(mode) + " "
	}
	in := m.input
	in.Width = max(width-lipgloss.Width(label)-lipgloss.Width(count)-4, 1)
	gap := max(width-lipgloss.Width(label)-lipgloss.Width(in.View())-lipgloss.Width(count), 1)
	return label + in.View() + strings.Repeat(" ", gap) + count
}
