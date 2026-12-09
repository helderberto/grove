package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/helderberto/grove/internal/git"
)

type confirmRemove struct {
	tree  git.Tree
	dirty bool
	err   error
}

type removedMsg struct {
	path string
	err  error
}

func (d Dash) openRemove() Dash {
	if d.focus != treesPanel || len(d.trees) == 0 {
		return d
	}
	t := d.trees[d.tree]
	if _, err := git.RemoveArgs(t); err != nil {
		return d
	}
	d.confirm = &confirmRemove{tree: t, dirty: d.dirty(t.Path)}
	return d
}

func (d Dash) handleConfirmKey(k string) (Dash, tea.Cmd) {
	switch k {
	case "ctrl+c":
		d.quitting = true
		return d, tea.Quit
	case "n", "N", "esc":
		d.confirm = nil
	case "y", "Y":
		t, remove := d.confirm.tree, d.remove
		return d, func() tea.Msg { return removedMsg{path: t.Path, err: remove(t)} }
	}
	return d, nil
}

func (d Dash) removed(msg removedMsg) Dash {
	if d.confirm == nil || d.confirm.tree.Path != msg.path {
		return d
	}
	if msg.err != nil {
		c := *d.confirm
		c.err = msg.err
		d.confirm = &c
		return d
	}
	var trees []git.Tree
	for _, t := range d.trees {
		if t.Path != msg.path {
			trees = append(trees, t)
		}
	}
	d.trees, d.confirm, d.sess = trees, nil, 0
	d.tree = clamp(d.tree, len(trees))
	return d
}

func (d Dash) confirmView() string {
	c := d.confirm
	text := lipgloss.NewStyle().Foreground(d.theme.Text)
	muted := lipgloss.NewStyle().Foreground(d.theme.Muted)
	state := "clean working tree"
	if c.dirty {
		state = "has uncommitted changes"
	}
	lines := []string{
		text.Bold(true).Render("Remove worktree " + c.tree.Name + "? (y/N)"),
		muted.Render("branch " + c.tree.Branch),
		muted.Render(state),
	}
	if c.err != nil {
		lines = append(lines, "", lipgloss.NewStyle().Foreground(d.theme.Gone).Width(max(d.width/2, minLeftWidth)).Render(c.err.Error()))
	}
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(d.theme.Accent).
		Padding(0, 2).
		Render(strings.Join(lines, "\n"))
	return lipgloss.Place(d.width, d.height, lipgloss.Center, lipgloss.Center, box)
}
