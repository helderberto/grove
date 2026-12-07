package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/helderberto/grove/internal/session"
)

func (m Model) renderList(l layout) string {
	if len(m.items) == 0 {
		return lipgloss.NewStyle().Foreground(Muted).Render("no matches")
	}
	end := min(m.offset+l.bodyH, len(m.items))
	rows := make([]string, 0, end-m.offset)
	for i := m.offset; i < end; i++ {
		rows = append(rows, m.renderRow(m.items[i], i == m.cursor, l.listW))
	}
	return strings.Join(rows, "\n")
}

func (m Model) renderRow(it Item, selected bool, width int) string {
	base := lipgloss.NewStyle().Foreground(Text)
	muted := lipgloss.NewStyle().Foreground(Muted)
	marker := " "
	if selected {
		base, muted = base.Background(SelectionBg), muted.Background(SelectionBg)
		marker = lipgloss.NewStyle().Background(SelectionBg).Foreground(Accent).Render("▌")
	}
	dot := base.Foreground(statusColor(it.Session.Status)).Render(m.icons.Status(it.Session.Status))
	age := muted.Render(relativeTime(m.now(), it.Session.LastActive))
	label, idx := rowLabel(it)
	room := max(width-lipgloss.Width(age)-5, 1)
	label = truncate(label, room)
	pad := base.Render(strings.Repeat(" ", max(room-len([]rune(label)), 0)))
	return marker + base.Render(" ") + dot + base.Render(" ") + highlight(label, idx, &base) + pad + base.Render(" ") + age
}

func rowLabel(it Item) (string, []int) {
	s := it.Session
	if s.Worktree == "" {
		return s.Repo, it.Repo
	}
	idx := append([]int{}, it.Repo...)
	offset := len([]rune(s.Repo)) + 1
	for _, i := range it.Worktree {
		idx = append(idx, i+offset)
	}
	return s.Repo + "/" + s.Worktree, idx
}

func statusColor(s session.Status) lipgloss.Color {
	if s == session.StatusGone {
		return Gone
	}
	return Live
}
