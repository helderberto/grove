package git

import (
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
)

func TestGroupByWorktree(t *testing.T) {
	worktrees := []Worktree{
		{Path: "/synthetic/repo"},
		{Path: "/synthetic/repo/.claude/worktrees/feat-x"},
	}
	tests := []struct {
		name string
		cwd  string
		want string
	}{
		{"main repo root", "/synthetic/repo", "/synthetic/repo"},
		{"main repo subdir", "/synthetic/repo/internal", "/synthetic/repo"},
		{"claude worktree", "/synthetic/repo/.claude/worktrees/feat-x", "/synthetic/repo/.claude/worktrees/feat-x"},
		{"claude worktree subdir", "/synthetic/repo/.claude/worktrees/feat-x/cmd", "/synthetic/repo/.claude/worktrees/feat-x"},
		{"no match", "/synthetic/other", ""},
		{"sibling prefix", "/synthetic/repo-two", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := session.Session{ID: tt.name, Cwd: tt.cwd}
			got := GroupByWorktree(worktrees, []session.Session{s})
			want := map[string][]session.Session{tt.want: {s}}
			assert.Equal(t, want, got)
		})
	}
}

func TestGroupByWorktreeKeepsOrder(t *testing.T) {
	a := session.Session{ID: "a", Cwd: "/synthetic/repo"}
	b := session.Session{ID: "b", Cwd: "/synthetic/repo/x"}
	got := GroupByWorktree([]Worktree{{Path: "/synthetic/repo"}}, []session.Session{a, b})
	assert.Equal(t, []session.Session{a, b}, got["/synthetic/repo"])
}
