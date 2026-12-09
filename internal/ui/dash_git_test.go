package ui

import (
	"errors"
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/helderberto/grove/internal/git"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func gitDash(read func(string) (git.Status, error)) Dash {
	d := NewDash(sampleTrees(), DashOptions{Status: read})
	next, _ := d.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return next.(Dash)
}

func echoStatus(dir string) (git.Status, error) {
	return git.Status{Branch: dir}, nil
}

func TestDashLoadsStatusForSelectedTree(t *testing.T) {
	d := gitDash(echoStatus)
	msg := d.Init()()
	assert.Equal(t, statusMsg{path: "/w/grove", status: git.Status{Branch: "/w/grove"}}, msg)
	d, cmd := pressDash(d, typed("j"))
	require.NotNil(t, cmd, "moving tree returns no cmd")
	assert.Equal(t, "/w/grove/.claude/worktrees/feat", cmd().(statusMsg).path)
	_, cmd = pressDash(d, typed("j"), typed("j"))
	assert.Nil(t, cmd, "staying on last tree reloads")
}

func TestDashWithoutStatusReader(t *testing.T) {
	d := newDash()
	assert.Nil(t, d.Init(), "init cmd without reader")
	assert.NotContains(t, d.View(), "Git", "git section without reader")
}

func TestDashDiscardsStaleStatus(t *testing.T) {
	d, _ := pressDash(gitDash(echoStatus), typed("j"), statusMsg{path: "/w/grove", status: git.Status{Branch: "stale-branch"}})
	out := d.View()
	assert.NotContains(t, out, "stale-branch")
	assert.Contains(t, out, "loading…")
	d, _ = pressDash(d, statusMsg{path: "/w/grove/.claude/worktrees/feat", status: git.Status{Branch: "fresh-branch"}})
	out = d.View()
	assert.Contains(t, out, "fresh-branch")
	assert.NotContains(t, out, "loading…")
}

func TestDashGitPreview(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	live := "\x1b[" + termenv.TrueColor.Color(string(Branch.Live)).Sequence(false) + "m"
	stale := "\x1b[" + termenv.TrueColor.Color(string(Branch.Stale)).Sequence(false) + "m"
	var files []git.FileChange
	for i := range 12 {
		files = append(files, git.FileChange{Code: "M", Path: fmt.Sprintf("src/f%02d.go", i)})
	}
	cases := []struct {
		name   string
		status git.Status
		err    error
		want   []string
		absent []string
	}{
		{
			"ahead behind",
			git.Status{Branch: "feat", Upstream: "origin/feat", Ahead: 3, Behind: 1},
			nil,
			[]string{"feat", live + "↑3", stale + "↓1"},
			nil,
		},
		{
			"changes",
			git.Status{Branch: "main", Files: files},
			nil,
			[]string{stale + "M", "src/f00.go", "src/f09.go", "+2 more"},
			[]string{"src/f10.go", "↑", "↓"},
		},
		{"clean", git.Status{Branch: "main", Upstream: "origin/main"}, nil, []string{live + "clean"}, nil},
		{"error", git.Status{}, errors.New("boom"), []string{"unavailable"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, _ := pressDash(gitDash(echoStatus), statusMsg{path: "/w/grove", status: c.status, err: c.err})
			out := d.View()
			for _, w := range append([]string{"Git", "Repo"}, c.want...) {
				assert.Contains(t, out, w)
			}
			for _, a := range c.absent {
				assert.NotContains(t, out, a)
			}
		})
	}
}
