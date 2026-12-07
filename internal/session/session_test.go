package session

import (
	"os"
	"testing"
	"time"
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
		if repo != c.repo || wt != c.worktree {
			t.Errorf("%q: got %q,%q want %q,%q", c.cwd, repo, wt, c.repo, c.worktree)
		}
	}
}

func TestStatusFor(t *testing.T) {
	if got := StatusFor(t.TempDir()); got != StatusLive {
		t.Errorf("existing dir: got %q", got)
	}
	if got := StatusFor("/definitely/not/here"); got != StatusGone {
		t.Errorf("missing dir: got %q", got)
	}
	f := t.TempDir() + "/file"
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := StatusFor(f); got != StatusGone {
		t.Errorf("file: got %q", got)
	}
}

func TestNew(t *testing.T) {
	dir := t.TempDir()
	s := New(Session{Cwd: dir, ID: "x"})
	if s.Status != StatusLive || s.Repo == "" {
		t.Errorf("unexpected %+v", s)
	}
}

func TestSortByRecent(t *testing.T) {
	now := time.Now()
	list := []Session{{ID: "old", LastActive: now.Add(-time.Hour)}, {ID: "new", LastActive: now}}
	SortByRecent(list)
	if list[0].ID != "new" {
		t.Errorf("got %v", list)
	}
}

func TestCollapse(t *testing.T) {
	got := CollapseText("  hello \n\t world  ", 200)
	if got != "hello world" {
		t.Errorf("got %q", got)
	}
	long := CollapseText(repeat("é", 300), 200)
	if r := []rune(long); len(r) != 200 {
		t.Errorf("len %d", len(r))
	}
}

func repeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}
