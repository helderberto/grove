package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type panel struct {
	Title         string
	Body          []string
	Width, Height int
	Focused       bool
	Theme         Theme
}

func (p panel) render() string {
	color := p.Theme.Border
	if p.Focused {
		color = p.Theme.Accent
	}
	border := lipgloss.NewStyle().Foreground(color)
	innerW, innerH := max(p.Width-2, 1), max(p.Height-2, 1)
	title := truncate(p.Title, innerW-1)
	fill := strings.Repeat("─", max(innerW-1-len([]rune(title)), 0))
	top := border.Render("╭─") + border.Bold(p.Focused).Render(title) + border.Render(fill+"╮")
	rows := p.Body[:min(len(p.Body), innerH)]
	body := lipgloss.NewStyle().Width(innerW).Height(innerH).MaxHeight(innerH).Render(strings.Join(rows, "\n"))
	sides := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderTop(false).BorderForeground(color).Render(body)
	return top + "\n" + sides
}

type dashRow struct {
	Icon      string
	IconColor lipgloss.Color
	Label     string
	Right     string
}

type rowStyle struct {
	Width    int
	Selected bool
	Theme    Theme
}

func (r dashRow) render(o rowStyle) string {
	base := lipgloss.NewStyle().Foreground(o.Theme.Text)
	muted := lipgloss.NewStyle().Foreground(o.Theme.Muted)
	marker := " "
	if o.Selected {
		base, muted = base.Background(o.Theme.Selection), muted.Background(o.Theme.Selection)
		marker = base.Foreground(o.Theme.Accent).Render("▌")
	}
	icon := ""
	if r.Icon != "" {
		icon = base.Foreground(r.IconColor).Render(r.Icon) + base.Render(" ")
	}
	right := muted.Render(r.Right)
	room := max(o.Width-2-lipgloss.Width(icon)-lipgloss.Width(right)-1, 1)
	label := truncate(r.Label, room)
	pad := strings.Repeat(" ", max(room-len([]rune(label)), 0))
	return marker + base.Render(" ") + icon + base.Render(label+pad+" ") + right
}

func listWindow(cursor, height int) int {
	return max(cursor-height+1, 0)
}
