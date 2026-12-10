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
	return sessionPreview(m.items[m.cursor], previewOptions{Width: width, Icons: m.icons, Now: m.now(), Theme: m.theme})
}

type previewOptions struct {
	Width int
	Icons Icons
	Now   time.Time
	Theme Theme
}

func sessionPreview(it Item, o previewOptions) string {
	width := o.Width
	if width <= labelWidth {
		return ""
	}
	s := it.Session
	text := lipgloss.NewStyle().Foreground(o.Theme.Text)
	wrap := lipgloss.NewStyle().Width(width)
	field := func(label, value string, idx []int) string {
		l := lipgloss.NewStyle().Foreground(o.Theme.Muted).Width(labelWidth).Render(label)
		v := lipgloss.NewStyle().Width(width - labelWidth).Render(o.Theme.highlight(value, idx, &text))
		return lipgloss.JoinHorizontal(lipgloss.Top, l, v)
	}
	worktree := s.Worktree
	if worktree == "" {
		worktree = "-"
	}
	agent := lipgloss.NewStyle().Foreground(o.Theme.agentColor(s.Agent)).Render(prefix(o.Icons.Agent, s.Agent))
	active := s.LastActive.Local().Format("2006-01-02 15:04") + " (" + relativeTime(o.Now, s.LastActive) + ")"
	var lines []string
	if s.Title != "" {
		lines = append(lines, field("Title", oneLine(s.Title), it.Title))
	}
	lines = append(lines,
		field("Repo", s.Repo, it.Repo),
		field("Worktree", prefix(o.Icons.Worktree, worktree), shift(it.Worktree, o.Icons.Worktree)),
		field("Branch", prefix(o.Icons.Branch, s.Branch), shift(it.Branch, o.Icons.Branch)),
		field("Path", s.Cwd, nil),
		field("Agent", agent, nil),
	)
	if s.Run != "" {
		run := lipgloss.NewStyle().Foreground(o.Theme.runColor(s)).Render(s.Run)
		lines = append(lines, field("Run", run, nil))
	}
	lines = append(lines,
		field("Session", s.ID, nil),
		field("Last active", active, nil),
		"",
		o.Theme.section("First prompt", wrap.Render(o.Theme.highlight(s.FirstPrompt, it.Prompt, &text))),
		"",
		o.Theme.section("Last prompt", wrap.Render(o.Theme.highlight(s.LastPrompt, it.Last, &text))),
	)
	if snip, hits, ok := snippet(s.Text, it.Words); ok {
		lines = append(lines, "", o.Theme.section("Transcript", wrap.Render(o.Theme.highlight(snip, hits, &text))))
	}
	if len(s.Files) > 0 {
		lines = append(lines, "", o.Theme.section("Files touched", wrap.Render(o.Theme.filesList(s))))
	}
	return strings.Join(lines, "\n")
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
