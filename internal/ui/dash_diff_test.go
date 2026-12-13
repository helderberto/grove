package ui

import (
	"os/exec"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/helderberto/grove/internal/git"
	"github.com/stretchr/testify/assert"
)

func changed(path string, codes ...string) statusMsg {
	var files []git.FileChange
	for _, c := range codes {
		files = append(files, git.FileChange{Code: c, Path: "f"})
	}
	return statusMsg{path: path, status: git.Status{Files: files}}
}

func TestDashDiff(t *testing.T) {
	t.Parallel()
	const main, feat = "/w/grove", "/w/grove/.claude/worktrees/feat"
	cases := []struct {
		name     string
		keys     []tea.Msg
		withDiff bool
		wantPath string
	}{
		{"v opens the selected worktree diff", []tea.Msg{changed(main, "M"), typed("v")}, true, main},
		{"v follows the tree selection", []tea.Msg{keyDown, changed(feat, "A"), typed("v")}, true, feat},
		{"v works from the sessions panel", []tea.Msg{changed(main, "M"), typed("2"), typed("v")}, true, main},
		{"v opens when untracked files sit beside changes", []tea.Msg{changed(main, "?", "D"), typed("v")}, true, main},
		{"v does nothing without a diff command", []tea.Msg{changed(main, "M"), typed("v")}, false, ""},
		{"v does nothing on a clean worktree", []tea.Msg{changed(main), typed("v")}, true, ""},
		{"v does nothing with only untracked files", []tea.Msg{changed(main, "?"), typed("v")}, true, ""},
		{"v does nothing before the status loads", []tea.Msg{typed("v")}, true, ""},
		{"v ignores the status of another tree", []tea.Msg{changed(main, "M"), keyDown, typed("v")}, true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var got string
			d := newDash()
			if tc.withDiff {
				d.diff = func(dir string) *exec.Cmd {
					got = dir
					return exec.CommandContext(t.Context(), "true")
				}
			}
			_, cmd := pressDash(d, tc.keys...)
			assert.Equal(t, tc.wantPath, got)
			assert.Equal(t, tc.wantPath != "", cmd != nil)
		})
	}
}
