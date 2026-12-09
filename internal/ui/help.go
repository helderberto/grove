package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type helpGroup struct {
	title    string
	bindings []key.Binding
}

func (m Model) handleHelpKey(msg tea.KeyMsg) (Model, tea.Cmd, bool) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.quitting = true
		return m, tea.Quit, true
	case tea.KeyEsc:
		m.helpOpen = false
		return m, nil, true
	}
	if key.Matches(msg, m.keys.Help) {
		m.helpOpen = false
	}
	return m, nil, true
}

func (m Model) helpGroups() []helpGroup {
	k := m.keys
	if m.vim {
		v := m.vimKeys
		return []helpGroup{
			{"Navigation", []key.Binding{v.Down, v.Up, v.Top, v.Bottom}},
			{"Actions", []key.Binding{k.Resume, k.ToggleFavorite, v.Filter, v.Normal, v.Quit}},
			{"View", []key.Binding{k.ToggleGone, k.ToggleGroup, k.ScrollDown, k.ScrollUp, k.Help, k.Settings}},
		}
	}
	return []helpGroup{
		{"Navigation", []key.Binding{k.Up, k.Down}},
		{"Actions", []key.Binding{k.Resume, k.ToggleFavorite, k.Quit}},
		{"View", []key.Binding{k.ToggleGone, k.ToggleGroup, k.ScrollDown, k.ScrollUp, k.Help, k.Settings}},
	}
}

func (m Model) helpOverlay() string {
	title := lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true)
	keyStyle := lipgloss.NewStyle().Foreground(m.theme.Accent).Width(m.helpKeyWidth() + 2)
	desc := lipgloss.NewStyle().Foreground(m.theme.Text)
	var lines []string
	for i, g := range m.helpGroups() {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, title.Render(g.title))
		for _, b := range g.bindings {
			lines = append(lines, keyStyle.Render(b.Help().Key)+desc.Render(b.Help().Desc))
		}
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Accent).
		Padding(0, 2).
		Render(strings.Join(lines, "\n"))
}

func (m Model) helpKeyWidth() int {
	w := 0
	for _, g := range m.helpGroups() {
		for _, b := range g.bindings {
			w = max(w, lipgloss.Width(b.Help().Key))
		}
	}
	return w
}
