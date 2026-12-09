package session

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepoWorktree(t *testing.T) {
	cases := []struct {
		cwd, repo, worktree string
	}{
		{"/home/a/code/grove", "grove", ""},
		{"/home/a/code/grove/", "grove", ""},
		{"/home/a/code/grove/.claude/worktrees/feat-x", "grove", "feat-x"},
		{"/home/a/code/grove/.claude/worktrees/feat-x/sub/dir", "grove", "feat-x"},
		{"/", "/", ""},
	}
	for _, c := range cases {
		repo, wt := RepoWorktree(c.cwd)
		assert.Equal(t, c.repo, repo, c.cwd)
		assert.Equal(t, c.worktree, wt, c.cwd)
	}
}

func TestStatusFor(t *testing.T) {
	assert.Equal(t, StatusLive, StatusFor(t.TempDir()), "existing dir")
	assert.Equal(t, StatusGone, StatusFor("/definitely/not/here"), "missing dir")
	f := t.TempDir() + "/file"
	require.NoError(t, os.WriteFile(f, nil, 0o600))
	assert.Equal(t, StatusGone, StatusFor(f), "file")
}

func TestNew(t *testing.T) {
	dir := t.TempDir()
	s := New(Session{Cwd: dir, ID: "x"})
	assert.Equal(t, StatusLive, s.Status)
	assert.NotEmpty(t, s.Repo)
}

func TestSortByRecent(t *testing.T) {
	now := time.Now()
	list := []Session{{ID: "old", LastActive: now.Add(-time.Hour)}, {ID: "new", LastActive: now}}
	SortByRecent(list)
	assert.Equal(t, "new", list[0].ID)
}

func TestCollapse(t *testing.T) {
	got := CollapseText("  hello \n\t world  ", 200)
	assert.Equal(t, "hello world", got)
	long := CollapseText(strings.Repeat("é", 300), 200)
	assert.Len(t, []rune(long), 200)
}
