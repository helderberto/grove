package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

const labelWidth = 13

func (m Model) renderPreview(width int) string {
	if len(m.items) == 0 {
		return ""
	}
	return sessionPreview(m.items[m.cursor], previewOptions{Width: width, Icons: m.icons, Now: m.now()})
}

type previewOptions struct {
	Width int
	Icons Icons
	Now   time.Time
}

func sessionPreview(it Item, o previewOptions) string {
	width := o.Width
	if width <= labelWidth {
		return ""
	}
	s := it.Session
	text := lipgloss.NewStyle().Foreground(Text)
	wrap := lipgloss.NewStyle().Width(width)
	field := func(label, value string, idx []int) string {
		l := lipgloss.NewStyle().Foreground(Muted).Width(labelWidth).Render(label)
		v := lipgloss.NewStyle().Width(width - labelWidth).Render(highlight(value, idx, &text))
		return lipgloss.JoinHorizontal(lipgloss.Top, l, v)
	}
	worktree := s.Worktree
	if worktree == "" {
		worktree = "-"
	}
	agent := lipgloss.NewStyle().Foreground(agentColor(s.Agent)).Render(prefix(o.Icons.Agent, s.Agent))
	active := s.LastActive.Local().Format("2006-01-02 15:04") + " (" + relativeTime(o.Now, s.LastActive) + ")"
	return strings.Join([]string{
		field("Repo", s.Repo, it.Repo),
		field("Worktree", prefix(o.Icons.Worktree, worktree), shift(it.Worktree, o.Icons.Worktree)),
		field("Branch", prefix(o.Icons.Branch, s.Branch), shift(it.Branch, o.Icons.Branch)),
		field("Path", s.Cwd, nil),
		field("Agent", agent, nil),
		field("Session", s.ID, nil),
		field("Last active", active, nil),
		"",
		section("First prompt", wrap.Render(highlight(s.FirstPrompt, it.Prompt, &text))),
		"",
		section("Last prompt", wrap.Render(text.Render(s.LastPrompt))),
	}, "\n")
}

func section(label, body string) string {
	l := lipgloss.NewStyle().Foreground(Muted).Render(label)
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

func agentColor(name string) lipgloss.Color {
	switch name {
	case "codex":
		return AgentCodex
	case "copilot":
		return AgentCopilot
	case "gemini":
		return AgentGemini
	case "grok":
		return AgentGrok
	}
	return AgentClaude
}
