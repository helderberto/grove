package ui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) footer(width int) string {
	h := help.New()
	h.Width = width
	muted := lipgloss.NewStyle().Foreground(m.theme.Muted)
	h.Styles.ShortKey = lipgloss.NewStyle().Foreground(m.theme.Accent)
	h.Styles.ShortDesc = muted
	h.Styles.ShortSeparator = muted
	h.Styles.Ellipsis = muted
	if m.notice != "" {
		return lipgloss.NewStyle().Foreground(m.theme.Stale).MaxWidth(width).Render(m.notice)
	}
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
	if m.group {
		k.ToggleGroup.SetHelp("ctrl+g", "ungroup")
	}
	if !m.vim {
		k.Help.SetEnabled(m.input.Value() == "")
		k.Settings.SetEnabled(m.input.Value() == "")
		return []key.Binding{k.Resume, k.Up, k.Down, k.ToggleGone, k.ScrollDown, k.ScrollUp, k.Quit, k.Help, k.Settings, k.ToggleGroup}
	}
	if m.filtering {
		return []key.Binding{k.Resume, k.Up, k.Down, k.ToggleGone, k.ScrollDown, k.ScrollUp, m.vimKeys.Normal, k.ToggleGroup}
	}
	v := m.vimKeys
	v.Up.SetEnabled(hasItems)
	v.Down.SetEnabled(hasItems)
	v.Top.SetEnabled(hasItems)
	v.Bottom.SetEnabled(hasItems)
	return []key.Binding{k.Resume, v.Down, v.Up, v.Top, v.Bottom, v.Filter, k.ToggleGone, k.ScrollDown, k.ScrollUp, v.Quit, k.Help, k.Settings, k.ToggleGroup}
}
