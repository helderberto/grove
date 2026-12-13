package ui

import (
	"cmp"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/helderberto/grove/internal/session"
)

const (
	minDashWidth  = 40
	minDashHeight = 10
	minLeftWidth  = 24
)

func (d Dash) View() string {
	if d.quitting || d.width < minDashWidth || d.height < minDashHeight {
		return ""
	}
	if d.confirm != nil {
		return d.confirmView()
	}
	bodyH := d.height - 1
	leftW := max(d.width/3, minLeftWidth)
	treesH := bodyH / 2
	sessionsH := bodyH - treesH
	left := lipgloss.JoinVertical(lipgloss.Left,
		panel{Title: "1 Trees", Body: d.treeRows(leftW-2, treesH-2), Width: leftW, Height: treesH, Focused: d.focus == treesPanel, Theme: d.theme}.render(),
		panel{Title: "2 Sessions", Body: d.sessionRows(leftW-2, sessionsH-2), Width: leftW, Height: sessionsH, Focused: d.focus == sessionsPanel, Theme: d.theme}.render(),
	)
	previewW := d.width - leftW
	preview := panel{Title: "Preview", Body: d.previewRows(previewW - 2), Width: previewW, Height: bodyH, Theme: d.theme}.render()
	return lipgloss.JoinHorizontal(lipgloss.Top, left, preview) + "\n" + d.dashFooter()
}

func (d Dash) treeRows(width, height int) []string {
	start := listWindow(d.tree, height)
	var rows []string
	for i := start; i < min(start+height, len(d.trees)); i++ {
		t := d.trees[i]
		r := dashRow{Label: t.Label(), Right: strconv.Itoa(len(t.Sessions))}
		rows = append(rows, r.render(rowStyle{Width: width, Selected: i == d.tree, Theme: d.theme}))
	}
	if len(rows) == 0 {
		return []string{lipgloss.NewStyle().Foreground(d.theme.Muted).Render(" no trees")}
	}
	return rows
}

func (d Dash) sessionRows(width, height int) []string {
	list := d.sessions()
	start := listWindow(d.sess, height)
	var rows []string
	for i := start; i < min(start+height, len(list)); i++ {
		s := list[i]
		r := dashRow{
			Icon:      d.icons.Status(s.Status),
			IconColor: d.theme.statusColor(s.Status),
			Label:     s.Agent + " " + session.CollapseText(cmp.Or(s.Title, s.FirstPrompt), width),
			Right:     relativeTime(d.now(), s.LastActive),
		}
		rows = append(rows, r.render(rowStyle{Width: width, Selected: i == d.sess, Theme: d.theme}))
	}
	if len(rows) == 0 {
		return []string{lipgloss.NewStyle().Foreground(d.theme.Muted).Render(" no sessions")}
	}
	return rows
}

func (d Dash) previewRows(width int) []string {
	var parts []string
	if status := d.gitPreview(width - 2); status != "" {
		parts = append(parts, status, "")
	}
	if s, ok := d.selected(); ok {
		parts = append(parts, sessionPreview(Item{Session: s}, previewOptions{Width: width - 2, Icons: d.icons, Now: d.now(), Theme: d.theme}))
	}
	if len(parts) == 0 {
		return nil
	}
	return strings.Split(lipgloss.NewStyle().PaddingLeft(1).Render(strings.Join(parts, "\n")), "\n")
}

func (d Dash) dashFooter() string {
	key := lipgloss.NewStyle().Foreground(d.theme.Accent)
	muted := lipgloss.NewStyle().Foreground(d.theme.Muted)
	parts := [][2]string{{"1/2", "panel"}, {"tab", "cycle"}, {"j/k", "move"}, {"⏎", "resume"}, {"d", "remove"}, {"v", "diff"}, {"/", "search"}, {"q", "quit"}}
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = key.Render(p[0]) + " " + muted.Render(p[1])
	}
	return lipgloss.NewStyle().MaxWidth(d.width).Render(" " + strings.Join(out, muted.Render(" • ")))
}
