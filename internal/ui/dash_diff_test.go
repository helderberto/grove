package ui

import (
	"os/exec"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

func TestDashDiff(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		keys     []tea.Msg
		withDiff bool
		wantPath string
	}{
		{"v opens the selected worktree diff", []tea.Msg{typed("v")}, true, "/w/grove"},
		{"v follows the tree selection", []tea.Msg{keyDown, typed("v")}, true, "/w/grove/.claude/worktrees/feat"},
		{"v works from the sessions panel", []tea.Msg{typed("2"), typed("v")}, true, "/w/grove"},
		{"v does nothing without a diff command", []tea.Msg{typed("v")}, false, ""},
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
			assert.Equal(t, tc.withDiff, cmd != nil)
		})
	}
}
