package session

import (
	"os"
	"path/filepath"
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
		{"/home/a/code/grove/.sandcastle/worktrees/feat-y/sub", "grove", "feat-y"},
		{"/home/a/code/grove/.sandwright/worktrees/feat-z/sub", "grove", "feat-z"},
		{"/", "/", ""},
	}
	for _, c := range cases {
		repo, wt := RepoWorktree(c.cwd)
		assert.Equal(t, c.repo, repo, c.cwd)
		assert.Equal(t, c.worktree, wt, c.cwd)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func TestResolverLive(t *testing.T) {
	root := t.TempDir()
	main := filepath.Join(root, "app")
	require.NoError(t, os.MkdirAll(filepath.Join(main, ".git", "worktrees", "feat"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(main, "cmd", "x"), 0o755))
	sibling := filepath.Join(root, "app-feat")
	writeFile(t, filepath.Join(sibling, ".git"), "gitdir: "+filepath.Join(main, ".git", "worktrees", "feat")+"\n")
	require.NoError(t, os.MkdirAll(filepath.Join(sibling, "pkg"), 0o755))
	sand := filepath.Join(main, ".sandcastle", "worktrees", "job-1")
	writeFile(t, filepath.Join(sand, ".git"), "gitdir: "+filepath.Join(main, ".git", "worktrees", "job-1")+"\n")
	relative := filepath.Join(root, "rel")
	writeFile(t, filepath.Join(relative, ".git"), "gitdir: ../app/.git/worktrees/rel\n")
	bare := filepath.Join(root, "proj.git")
	require.NoError(t, os.MkdirAll(bare, 0o755))
	barewt := filepath.Join(root, "proj-wt")
	writeFile(t, filepath.Join(barewt, ".git"), "gitdir: "+filepath.Join(bare, "worktrees", "wt")+"\n")
	submodule := filepath.Join(main, "vendor", "lib")
	writeFile(t, filepath.Join(submodule, ".git"), "gitdir: "+filepath.Join(main, ".git", "modules", "lib")+"\n")
	plain := filepath.Join(root, "notes")
	require.NoError(t, os.MkdirAll(plain, 0o755))
	broken := filepath.Join(root, "broken")
	writeFile(t, filepath.Join(broken, ".git"), "garbage")

	cases := []struct {
		name, cwd, repo, worktree string
	}{
		{"main checkout", main, "app", ""},
		{"main subdir", filepath.Join(main, "cmd", "x"), "app", ""},
		{"sibling linked worktree", sibling, "app", "app-feat"},
		{"linked worktree subdir", filepath.Join(sibling, "pkg"), "app", "app-feat"},
		{"linked worktree inside main", sand, "app", "job-1"},
		{"relative gitdir", relative, "app", "rel"},
		{"bare main repo", barewt, "proj", "proj-wt"},
		{"submodule is a plain checkout", submodule, "lib", ""},
		{"not a repo", plain, "notes", ""},
		{"unparsable git file", broken, "broken", ""},
	}
	r := NewResolver()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := r.New(Session{Cwd: c.cwd})
			assert.Equal(t, c.repo, s.Repo)
			assert.Equal(t, c.worktree, s.Worktree)
			assert.Equal(t, StatusLive, s.Status)
		})
	}
}

func TestResolverGoneUsesMarkers(t *testing.T) {
	cases := []struct {
		cwd, repo, worktree string
	}{
		{"/gone/app/.claude/worktrees/feat", "app", "feat"},
		{"/gone/app/.sandcastle/worktrees/job-1/sub", "app", "job-1"},
		{"/gone/app/.sandwright/worktrees/job-2/sub", "app", "job-2"},
		{"/gone/app-feat", "app-feat", ""},
	}
	r := NewResolver()
	for _, c := range cases {
		s := r.New(Session{Cwd: c.cwd})
		assert.Equal(t, c.repo, s.Repo, c.cwd)
		assert.Equal(t, c.worktree, s.Worktree, c.cwd)
		assert.Equal(t, StatusGone, s.Status, c.cwd)
	}
}

func TestResolverCachesPerDirectory(t *testing.T) {
	root := t.TempDir()
	main := filepath.Join(root, "app")
	require.NoError(t, os.MkdirAll(filepath.Join(main, ".git"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(main, "sub"), 0o755))
	r := NewResolver()
	assert.Equal(t, "app", r.New(Session{Cwd: filepath.Join(main, "sub")}).Repo)
	require.NoError(t, os.RemoveAll(filepath.Join(main, ".git")))
	assert.Equal(t, "app", r.New(Session{Cwd: filepath.Join(main, "sub")}).Repo)
	assert.Equal(t, "app", r.New(Session{Cwd: main}).Repo)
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

func TestSortByRecentPutsRunsThatNeedYouFirst(t *testing.T) {
	now := time.Now()
	list := []Session{
		{ID: "new", LastActive: now},
		{ID: "running", Run: "running", LastActive: now.Add(-time.Minute)},
		{ID: "failed", Run: "failed", LastActive: now.Add(-2 * time.Hour)},
		{ID: "blocked", Run: "blocked", LastActive: now.Add(-time.Hour)},
	}
	SortByRecent(list)
	ids := make([]string, 0, len(list))
	for _, s := range list {
		ids = append(ids, s.ID)
	}
	assert.Equal(t, []string{"blocked", "failed", "new", "running"}, ids)
}

func TestNeedsYou(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{"blocked": true, "failed": true, "running": false, "done": false, "": false}
	for run, want := range cases {
		t.Run(run, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, want, Session{Run: run}.NeedsYou())
		})
	}
}

func TestCollapse(t *testing.T) {
	got := CollapseText("  hello \n\t world  ", 200)
	assert.Equal(t, "hello world", got)
	long := CollapseText(strings.Repeat("é", 300), 200)
	assert.Len(t, []rune(long), 200)
}
