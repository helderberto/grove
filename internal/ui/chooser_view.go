package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/helderberto/grove/internal/session"
)

const (
	chooserChrome  = 5
	chooserListW   = 32
	variantW       = 5
	chooserMinWide = 58
)

func (c Chooser) listHeight() int { return max(c.height-chooserChrome, 0) }

func (c Chooser) View() string {
	contentW, bodyH := c.width-4, c.listHeight()
	if c.done || contentW < 10 || bodyH < 1 {
		return ""
	}
	rule := lipgloss.NewStyle().Foreground(c.theme.Border).Render(strings.Repeat("─", contentW))
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(c.theme.Accent).
		Padding(0, 1).
		Render(strings.Join([]string{c.promptLine(contentW), rule, c.body(contentW, bodyH)}, "\n"))
	footer := lipgloss.NewStyle().PaddingLeft(2).MaxWidth(c.width - 2).Render(c.footer())
	return lipgloss.JoinVertical(lipgloss.Left, box, footer)
}

func (c Chooser) body(width, height int) string {
	listW := min(chooserListW, width)
	list := lipgloss.NewStyle().Width(listW).Height(height).MaxHeight(height).Render(c.renderList(listW, height))
	if width < chooserMinWide || len(c.shown) == 0 {
		return list
	}
	sep := lipgloss.NewStyle().Foreground(c.theme.Border).Render(separator)
	sepCol := strings.TrimSuffix(strings.Repeat(sep+"\n", height), "\n")
	preview := previewSample(c.shown[c.cursor].theme, width-listW-lipgloss.Width(separator), height)
	return lipgloss.JoinHorizontal(lipgloss.Top, list, sepCol, preview)
}

func (c Chooser) promptLine(width int) string {
	count := lipgloss.NewStyle().Foreground(c.theme.Muted).Render(countLabel(len(c.shown), len(c.themes)))
	label := ""
	if c.vim {
		mode := "NORMAL"
		if c.filtering {
			mode = "FILTER"
		}
		label = lipgloss.NewStyle().Foreground(c.theme.Accent).Bold(true).Render(mode) + " "
	}
	in := c.input
	in.Width = max(width-lipgloss.Width(label)-lipgloss.Width(count)-4, 1)
	gap := max(width-lipgloss.Width(label)-lipgloss.Width(in.View())-lipgloss.Width(count), 1)
	return label + in.View() + strings.Repeat(" ", gap) + count
}

func countLabel(shown, total int) string {
	return fmt.Sprintf("%d/%d", shown, total)
}

func (c Chooser) renderList(width, height int) string {
	if len(c.shown) == 0 {
		return lipgloss.NewStyle().Foreground(c.theme.Muted).Render("no matches")
	}
	end := min(c.offset+height, len(c.shown))
	rows := make([]string, 0, end-c.offset)
	for i := c.offset; i < end; i++ {
		rows = append(rows, c.renderThemeRow(c.shown[i], i == c.cursor, width))
	}
	return strings.Join(rows, "\n")
}

func (c Chooser) renderThemeRow(m themeMatch, selected bool, width int) string {
	base := lipgloss.NewStyle().Foreground(c.theme.Text)
	marker := " "
	if selected {
		base = base.Background(c.theme.Selection)
		marker = base.Foreground(c.theme.Accent).Render("▌")
	}
	dot := " "
	if m.theme.Name == c.current {
		dot = base.Foreground(c.theme.Accent).Render("●")
	}
	room := max(width-5-variantW, 1)
	name := truncate(m.theme.Name, room)
	pad := base.Render(strings.Repeat(" ", max(room-len([]rune(name)), 0)))
	variant := base.Foreground(c.theme.Muted).Render(" " + fmt.Sprintf("%*s", variantW, m.theme.Variant))
	return marker + base.Render(" ") + dot + base.Render(" ") + c.theme.highlight(name, m.idx, &base) + pad + variant
}

func (c Chooser) footer() string {
	muted := lipgloss.NewStyle().Foreground(c.theme.Muted)
	accent := lipgloss.NewStyle().Foreground(c.theme.Accent)
	var parts []string
	for _, h := range [][2]string{{"⏎", "save as default"}, {"↑/↓", "preview"}, {"esc", "cancel"}} {
		parts = append(parts, accent.Render(h[0])+" "+muted.Render(h[1]))
	}
	return strings.Join(parts, muted.Render(" • "))
}

func sampleSessions(now time.Time) []session.Session {
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	return []session.Session{
		{Agent: "claude", Repo: "grove", Worktree: "themes", FirstPrompt: "add a theme chooser", Status: session.StatusLive, LastActive: ago(2 * time.Minute)},
		{Agent: "codex", Repo: "grove", FirstPrompt: "fix flaky test", Status: session.StatusLive, LastActive: ago(3 * time.Hour)},
		{Agent: "copilot", Repo: "dotfiles", FirstPrompt: "tune zsh prompt", Status: session.StatusLive, LastActive: ago(26 * time.Hour)},
		{Agent: "gemini", Repo: "old-site", FirstPrompt: "migrate to vite", Status: session.StatusGone, LastActive: ago(9 * 24 * time.Hour)},
	}
}

func previewSample(t Theme, width, height int) string {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	m := New(sampleSessions(now), Options{ShowGone: true, Theme: t, Now: func() time.Time { return now }})
	var lines []string
	for i, it := range m.items {
		if i == 0 {
			it.Repo = []int{0, 1, 2}
		}
		lines = append(lines, m.renderRow(it, i == 1, width))
	}
	lines = append(lines, "", agentLegend(t), Swatch(t))
	lines = lines[:min(len(lines), height)]
	return paintBackground(lines, width, t.Bg)
}

func agentLegend(t Theme) string {
	var parts []string
	for _, a := range []string{"claude", "codex", "copilot", "gemini", "grok"} {
		parts = append(parts, lipgloss.NewStyle().Foreground(t.agentColor(a)).Render(a))
	}
	return strings.Join(parts, " ")
}

func paintBackground(lines []string, width int, bg lipgloss.Color) string {
	paint := lipgloss.NewStyle().Background(bg)
	probe := paint.Render("x")
	on, _, _ := strings.Cut(probe, "x")
	out := make([]string, len(lines))
	for i, l := range lines {
		l = on + strings.ReplaceAll(l, "\x1b[0m", "\x1b[0m"+on)
		out[i] = l + paint.Render(strings.Repeat(" ", max(width-lipgloss.Width(l), 0)))
	}
	return strings.Join(out, "\n")
}
