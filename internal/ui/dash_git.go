package ui

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/helderberto/grove/internal/git"
)

const maxGitFiles = 10

type statusMsg struct {
	path   string
	status git.Status
	err    error
}

func (d Dash) selectedPath() string {
	if len(d.trees) == 0 {
		return ""
	}
	return d.trees[d.tree].Path
}

func (d Dash) loadStatus() tea.Cmd {
	path, read := d.selectedPath(), d.readStatus
	if read == nil || path == "" {
		return nil
	}
	return func() tea.Msg {
		s, err := read(path)
		return statusMsg{path: path, status: s, err: err}
	}
}

func (d *Dash) receiveStatus(msg statusMsg) {
	if msg.path == d.selectedPath() {
		d.git = msg
	}
}

func (d Dash) gitPreview(width int) string {
	if d.readStatus == nil || d.selectedPath() == "" {
		return ""
	}
	muted := lipgloss.NewStyle().Foreground(d.theme.Muted)
	switch {
	case d.git.path != d.selectedPath():
		return d.theme.section("Git", muted.Render("loading…"))
	case d.git.err != nil:
		return d.theme.section("Git", muted.Render("unavailable"))
	}
	return d.theme.section("Git", strings.Join(d.gitLines(width), "\n"))
}

func (d Dash) gitLines(width int) []string {
	s := d.git.status
	text := lipgloss.NewStyle().Foreground(d.theme.Text)
	live := lipgloss.NewStyle().Foreground(d.theme.Live)
	stale := lipgloss.NewStyle().Foreground(d.theme.Stale)
	head := text.Render(truncate(s.Branch, width))
	if s.Ahead > 0 {
		head += " " + live.Render("↑"+strconv.Itoa(s.Ahead))
	}
	if s.Behind > 0 {
		head += " " + stale.Render("↓"+strconv.Itoa(s.Behind))
	}
	lines := []string{head}
	if len(s.Files) == 0 {
		return append(lines, live.Render("clean"))
	}
	for _, f := range s.Files[:min(len(s.Files), maxGitFiles)] {
		lines = append(lines, stale.Render(f.Code)+" "+text.Render(truncate(f.Path, width-2)))
	}
	if extra := len(s.Files) - maxGitFiles; extra > 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(d.theme.Muted).Render("+"+strconv.Itoa(extra)+" more"))
	}
	return lines
}
