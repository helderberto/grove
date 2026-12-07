package ui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) footer(width int) string {
	h := help.New()
	h.Width = width
	muted := lipgloss.NewStyle().Foreground(Muted)
	h.Styles.ShortKey = lipgloss.NewStyle().Foreground(Accent)
	h.Styles.ShortDesc = muted
	h.Styles.ShortSeparator = muted
	h.Styles.Ellipsis = muted
	// bubbles help still appends an item when its ellipsis does not fit.
	return lipgloss.NewStyle().MaxWidth(width).Render(h.ShortHelpView(m.footerKeys()))
}

func (m Model) footerKeys() []key.Binding {
	k := m.keys
	hasItems := len(m.items) > 0
	k.Resume.SetEnabled(hasItems)
	k.Up.SetEnabled(hasItems)
	k.Down.SetEnabled(hasItems)
	k.ScrollDown.SetEnabled(hasItems)
	k.ScrollUp.SetEnabled(hasItems)
	if m.showGone {
		k.ToggleGone.SetHelp("ctrl+a", "hide gone")
	}
	k.Help.SetEnabled(m.input.Value() == "")
	return []key.Binding{k.Resume, k.Up, k.Down, k.ToggleGone, k.ScrollDown, k.ScrollUp, k.Quit, k.Help}
}
