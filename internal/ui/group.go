package ui

import (
	"fmt"
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) arrange(items []Item) []Item {
	if !m.group {
		return items
	}
	return groupItems(items)
}

func groupItems(items []Item) []Item {
	var order []string
	byRepo := map[string][]Item{}
	latest := map[string]time.Time{}
	for _, it := range items {
		repo := it.Session.Repo
		if _, ok := byRepo[repo]; !ok {
			order = append(order, repo)
		}
		byRepo[repo] = append(byRepo[repo], it)
		if it.Session.LastActive.After(latest[repo]) {
			latest[repo] = it.Session.LastActive
		}
	}
	slices.SortStableFunc(order, func(a, b string) int { return latest[b].Compare(latest[a]) })
	out := make([]Item, 0, len(items)+len(order))
	for _, repo := range order {
		out = append(out, Item{Header: true, Group: repo, Count: len(byRepo[repo])})
		out = append(out, byRepo[repo]...)
	}
	return out
}

func (m Model) toggleGroup() (Model, tea.Cmd, bool) {
	id := ""
	if len(m.items) > 0 {
		id = m.items[m.cursor].Session.ID
	}
	m.group = !m.group
	m.refilter()
	if i := slices.IndexFunc(m.items, func(it Item) bool { return !it.Header && it.Session.ID == id }); i >= 0 {
		m.cursor = i
		m.scroll()
		m.resetPreview()
	}
	return m, nil, true
}

func (m Model) sessionCount() int {
	n := 0
	for _, it := range m.items {
		if !it.Header {
			n++
		}
	}
	return n
}

func (m Model) renderHeader(it Item, width int) string {
	count := fmt.Sprintf(" %d", it.Count)
	name := lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true).Render(truncate(it.Group, max(width-len(count)-2, 1)))
	return "  " + name + lipgloss.NewStyle().Foreground(m.theme.Muted).Render(count)
}
