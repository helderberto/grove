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
	text := lipgloss.NewStyle().Foreground(m.theme.Text)
	wrap := lipgloss.NewStyle().Width(width)
	field := func(label, value string, idx []int) string {
		l := lipgloss.NewStyle().Foreground(m.theme.Muted).Width(labelWidth).Render(label)
		v := lipgloss.NewStyle().Width(width - labelWidth).Render(m.theme.highlight(value, idx, &text))
		return lipgloss.JoinHorizontal(lipgloss.Top, l, v)
	}
	worktree := s.Worktree
	if worktree == "" {
		worktree = "-"
	}
	agent := lipgloss.NewStyle().Foreground(m.theme.agentColor(s.Agent)).Render(prefix(m.icons.Agent, s.Agent))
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
		m.theme.section("First prompt", wrap.Render(m.theme.highlight(s.FirstPrompt, it.Prompt, &text))),
		"",
		m.theme.section("Last prompt", wrap.Render(text.Render(s.LastPrompt))),
	}, "\n")
}

func (t Theme) section(label, body string) string {
	l := lipgloss.NewStyle().Foreground(t.Muted).Render(label)
	return l + "\n" + body
}

func (m *Model) syncPreview() {
	l := m.layout()
	m.preview.Width, m.preview.Height = l.previewW, l.previewH
	m.preview.SetContent(m.renderPreview(l.previewW))
}

func (m *Model) resetPreview() {
	m.syncPreview()
	m.preview.GotoTop()
}

func (t Theme) agentColor(name string) lipgloss.Color {
	switch name {
	case "codex":
		return t.AgentCodex
	case "copilot":
		return t.AgentCopilot
	case "gemini":
		return t.AgentGemini
	case "grok":
		return t.AgentGrok
	}
	return t.AgentClaude
}
