package git

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoveArgs(t *testing.T) {
	wt := "/synthetic/app/.claude/worktrees/feat"
	cases := []struct {
		name    string
		tree    Tree
		want    []string
		wantErr bool
	}{
		{"claude worktree", Tree{Repo: "app", Name: "feat", Path: wt}, []string{"-C", "/synthetic/app", "worktree", "remove", wt}, false},
		{"main worktree", Tree{Repo: "app", Path: "/synthetic/app"}, nil, true},
		{"main worktree under claude worktrees", Tree{Repo: "app", Path: "/synthetic/app/.claude/worktrees/x"}, nil, true},
		{"linked outside claude worktrees", Tree{Repo: "app", Name: "idle", Path: "/synthetic/app-wt/idle"}, nil, true},
		{"worktrees dir itself", Tree{Repo: "app", Name: "worktrees", Path: "/synthetic/app/.claude/worktrees/"}, nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := RemoveArgs(c.tree)
			if c.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, c.want, got)
			assert.NotContains(t, got, "--force")
			assert.NotContains(t, got, "-f")
		})
	}
}

func gitRun(t *testing.T, args ...string) {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "git", args...).CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, out)
}

func tempRepoWithWorktree(t *testing.T) (string, Tree) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	gitRun(t, "init", "-q", "-b", "main", dir)
	gitRun(t, "-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "init")
	wt := filepath.Join(dir, ".claude", "worktrees", "feat")
	gitRun(t, "-C", dir, "worktree", "add", "-q", "-b", "feat", wt)
	list, err := List(t.Context(), dir)
	require.NoError(t, err)
	require.Len(t, list, 2)
	return dir, repoTrees(list)[1]
}

func TestRemoveCleanWorktree(t *testing.T) {
	dir, tree := tempRepoWithWorktree(t)
	assert.False(t, Dirty(t.Context(), tree.Path), "clean tree reported dirty")
	require.NoError(t, Remove(t.Context(), tree))
	_, err := os.Stat(tree.Path)
	require.ErrorIs(t, err, fs.ErrNotExist, "worktree still on disk")
	list, err := List(t.Context(), dir)
	require.NoError(t, err)
	assert.Len(t, list, 1)
}

func TestRemoveDirtyWorktreeFails(t *testing.T) {
	_, tree := tempRepoWithWorktree(t)
	require.NoError(t, os.WriteFile(filepath.Join(tree.Path, "wip.txt"), []byte("x"), 0o600))
	assert.True(t, Dirty(t.Context(), tree.Path), "dirty tree reported clean")
	err := Remove(t.Context(), tree)
	require.ErrorContains(t, err, "untracked")
	_, err = os.Stat(filepath.Join(tree.Path, "wip.txt"))
	assert.NoError(t, err, "file deleted")
}

func TestRemoveRefusesMain(t *testing.T) {
	dir, _ := tempRepoWithWorktree(t)
	require.Error(t, Remove(t.Context(), Tree{Repo: filepath.Base(dir), Path: dir}))
	_, err := os.Stat(dir)
	assert.NoError(t, err)
}
