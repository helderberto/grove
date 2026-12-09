package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const settingsWidth = 26

func (m Model) settingsOverlay() string {
	s := m.settings
	title := lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true)
	value := lipgloss.NewStyle().Foreground(m.theme.Text)
	gone := "off"
	if s.showGone {
		gone = "on"
	}
	grouped := "off"
	if s.group {
		grouped = "on"
	}
	lines := []string{title.Render("Settings"), "", m.fieldLabel(themeField, "Theme")}
	lines = append(lines, m.themeRows()...)
	lines = append(lines, "",
		m.fieldLabel(keymapField, "Keymap")+value.Render(keymapName(s.vim)),
		m.fieldLabel(goneField, "Show gone")+value.Render(gone),
		m.fieldLabel(groupField, "Group by repo")+value.Render(grouped),
		"", m.settingsHint(),
	)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Accent).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

func (m Model) fieldLabel(f settingsField, name string) string {
	style := lipgloss.NewStyle().Foreground(m.theme.Muted).Width(17)
	if m.settings.field == f {
		return style.Foreground(m.theme.Accent).Bold(true).Render("› " + name)
	}
	return style.Render("  " + name)
}

func (m Model) themeRows() []string {
	themes := m.settings.themes
	n := min(len(themes), 10, max(m.height-12, 3))
	start := min(max(m.settings.theme-n/2, 0), len(themes)-n)
	var rows []string
	for i := start; i < start+n; i++ {
		rows = append(rows, dashRow{Label: themes[i].Name}.render(rowStyle{Width: settingsWidth, Selected: i == m.settings.theme, Theme: m.theme}))
	}
	return rows
}

func (m Model) settingsHint() string {
	k := settingsKeys
	muted := lipgloss.NewStyle().Foreground(m.theme.Muted)
	accent := lipgloss.NewStyle().Foreground(m.theme.Accent)
	var parts []string
	for _, b := range []key.Binding{k.Apply, k.Next, k.Cancel} {
		parts = append(parts, accent.Render(b.Help().Key)+" "+muted.Render(b.Help().Desc))
	}
	return strings.Join(parts, muted.Render(" • "))
}

func overlay(bg, fg string) string {
	bgLines, fgLines := strings.Split(bg, "\n"), strings.Split(fg, "\n")
	fgW := lipgloss.Width(fg)
	if len(fgLines) > len(bgLines) || fgW > lipgloss.Width(bg) {
		return fg
	}
	top, left := (len(bgLines)-len(fgLines))/2, (lipgloss.Width(bg)-fgW)/2
	for i, line := range fgLines {
		b := bgLines[top+i]
		head := ansi.Truncate(b, left, "")
		head += strings.Repeat(" ", left-ansi.StringWidth(head))
		bgLines[top+i] = head + line + ansi.TruncateLeft(b, left+fgW, "")
	}
	return strings.Join(bgLines, "\n")
}
