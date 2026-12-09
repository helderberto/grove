package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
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
			if (err != nil) != c.wantErr {
				t.Fatalf("err %v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %v want %v", got, c.want)
			}
			if slices.Contains(got, "--force") || slices.Contains(got, "-f") {
				t.Errorf("args force: %v", got)
			}
		})
	}
}

func gitRun(t *testing.T, args ...string) {
	t.Helper()
	if out, err := exec.CommandContext(t.Context(), "git", args...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

func tempRepoWithWorktree(t *testing.T) (string, Tree) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	gitRun(t, "init", "-q", "-b", "main", dir)
	gitRun(t, "-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "init")
	wt := filepath.Join(dir, ".claude", "worktrees", "feat")
	gitRun(t, "-C", dir, "worktree", "add", "-q", "-b", "feat", wt)
	list, err := List(t.Context(), dir)
	if err != nil || len(list) != 2 {
		t.Fatalf("list %+v %v", list, err)
	}
	return dir, repoTrees(list)[1]
}

func TestRemoveCleanWorktree(t *testing.T) {
	dir, tree := tempRepoWithWorktree(t)
	if Dirty(t.Context(), tree.Path) {
		t.Error("clean tree reported dirty")
	}
	if err := Remove(t.Context(), tree); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tree.Path); !os.IsNotExist(err) {
		t.Errorf("worktree still on disk: %v", err)
	}
	if list, _ := List(t.Context(), dir); len(list) != 1 {
		t.Errorf("list %+v", list)
	}
}

func TestRemoveDirtyWorktreeFails(t *testing.T) {
	_, tree := tempRepoWithWorktree(t)
	if err := os.WriteFile(filepath.Join(tree.Path, "wip.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !Dirty(t.Context(), tree.Path) {
		t.Error("dirty tree reported clean")
	}
	err := Remove(t.Context(), tree)
	if err == nil || !strings.Contains(err.Error(), "untracked") {
		t.Fatalf("err %v", err)
	}
	if _, err := os.Stat(filepath.Join(tree.Path, "wip.txt")); err != nil {
		t.Errorf("file deleted: %v", err)
	}
}

func TestRemoveRefusesMain(t *testing.T) {
	dir, _ := tempRepoWithWorktree(t)
	if err := Remove(t.Context(), Tree{Repo: filepath.Base(dir), Path: dir}); err == nil {
		t.Fatal("want error")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Error(err)
	}
}
