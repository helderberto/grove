package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const labelWidth = 13

func (m Model) renderPreview(width int) string {
	if len(m.items) == 0 || width <= labelWidth {
		return ""
	}
	it := m.items[m.cursor]
	s := it.Session
	text := lipgloss.NewStyle().Foreground(Text)
	field := func(label, value string, idx []int) string {
		l := lipgloss.NewStyle().Foreground(Muted).Width(labelWidth).Render(label)
		v := lipgloss.NewStyle().Width(width - labelWidth).Render(highlight(value, idx, &text))
		return lipgloss.JoinHorizontal(lipgloss.Top, l, v)
	}
	worktree := s.Worktree
	if worktree == "" {
		worktree = "-"
	}
	agent := lipgloss.NewStyle().Foreground(agentColor(s.Agent)).Render(prefix(m.icons.Agent, s.Agent))
	active := s.LastActive.Local().Format("2006-01-02 15:04") + " (" + relativeTime(m.now(), s.LastActive) + ")"
	return strings.Join([]string{
		field("Repo", s.Repo, it.Repo),
		field("Worktree", prefix(m.icons.Worktree, worktree), shift(it.Worktree, m.icons.Worktree)),
		field("Branch", prefix(m.icons.Branch, s.Branch), shift(it.Branch, m.icons.Branch)),
		field("Path", s.Cwd, nil),
		field("Agent", agent, nil),
		field("Session", s.ID, nil),
		field("Last active", active, nil),
		"",
		field("Prompt", s.FirstPrompt, it.Prompt),
	}, "\n")
}

func agentColor(name string) lipgloss.Color {
	if name == "codex" {
		return AgentCodex
	}
	return AgentClaude
}
