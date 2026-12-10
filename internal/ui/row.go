package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/helderberto/grove/internal/session"
)

func (m Model) renderList(l layout) string {
	if len(m.items) == 0 {
		return lipgloss.NewStyle().Foreground(m.theme.Muted).Render("no matches")
	}
	end := min(m.offset+l.listH, len(m.items))
	rows := make([]string, 0, end-m.offset)
	for i := m.offset; i < end; i++ {
		rows = append(rows, m.renderRow(m.items[i], i == m.cursor, l.listW))
	}
	return strings.Join(rows, "\n")
}

func (m Model) renderRow(it Item, selected bool, width int) string {
	if it.Header {
		return m.renderHeader(it, width)
	}
	base := lipgloss.NewStyle().Foreground(m.theme.Text)
	muted := lipgloss.NewStyle().Foreground(m.theme.Muted)
	marker := " "
	if selected {
		base, muted = base.Background(m.theme.Selection), muted.Background(m.theme.Selection)
		marker = lipgloss.NewStyle().Background(m.theme.Selection).Foreground(m.theme.Accent).Render("▌")
	}
	icon := m.icons.Status(it.Session.Status)
	if m.favorites[it.Session.ID] {
		icon = "★"
	}
	dot := base.Foreground(m.theme.statusColor(it.Session.Status)).Render(icon)
	age := muted.Render(relativeTime(m.now(), it.Session.LastActive))
	label, idx := rowLabel(it)
	room := max(width-lipgloss.Width(age)-5, 1)
	label = truncate(label, room)
	text := m.theme.highlight(label, idx, &base)
	used := len([]rune(label))
	if run := it.Session.Run; run != "" && room-used-1 > 0 {
		run = truncate(run, room-used-1)
		text += base.Render(" ") + base.Foreground(m.theme.runColor(it.Session)).Render(run)
		used += 1 + len([]rune(run))
	}
	desc, descIdx := it.Session.FirstPrompt, it.Prompt
	if it.Session.Title != "" && (len(it.Title) > 0 || len(it.Prompt) == 0) {
		desc, descIdx = it.Session.Title, it.Title
	}
	if rest := room - used - 1; rest > 0 && desc != "" {
		prompt := truncate(oneLine(desc), rest)
		text += base.Render(" ") + m.theme.highlight(prompt, descIdx, &muted)
		used += 1 + len([]rune(prompt))
	}
	pad := base.Render(strings.Repeat(" ", max(room-used, 0)))
	return marker + base.Render(" ") + dot + base.Render(" ") + text + pad + base.Render(" ") + age
}

func oneLine(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		return r
	}, s)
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

func (t Theme) runColor(s session.Session) lipgloss.Color {
	if s.NeedsYou() {
		return t.Stale
	}
	return t.Muted
}

func (t Theme) statusColor(s session.Status) lipgloss.Color {
	if s == session.StatusGone {
		return t.Gone
	}
	return t.Live
}
