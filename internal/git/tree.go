package git

import (
	"context"
	"path/filepath"

	"github.com/helderberto/grove/internal/session"
)

type Tree struct {
	Repo     string
	Name     string
	Main     string
	Path     string
	Branch   string
	Sessions []session.Session
}

type Lister func(ctx context.Context, dir string) ([]Worktree, error)

func (t Tree) Label() string {
	if t.Name == "" {
		return t.Repo
	}
	return t.Repo + "/" + t.Name
}

func Trees(ctx context.Context, sessions []session.Session, list Lister) []Tree {
	var trees []Tree
	var worktrees []Worktree
	failed := map[string]bool{}
	for _, s := range sessions {
		cwd := filepath.Clean(s.Cwd)
		if Owner(worktrees, cwd) != "" || failed[cwd] {
			continue
		}
		found, err := list(ctx, cwd)
		if err != nil || len(found) == 0 {
			failed[cwd] = true
			continue
		}
		worktrees = append(worktrees, found...)
		trees = append(trees, repoTrees(found)...)
	}
	groups := GroupByWorktree(worktrees, sessions)
	for i := range trees {
		trees[i].Sessions = groups[trees[i].Path]
	}
	return append(trees, plainTrees(groups[""])...)
}

func repoTrees(worktrees []Worktree) []Tree {
	repo := filepath.Base(worktrees[0].Path)
	trees := make([]Tree, len(worktrees))
	for i, w := range worktrees {
		trees[i] = Tree{Repo: repo, Main: worktrees[0].Path, Path: w.Path, Branch: w.Branch}
		if i > 0 {
			trees[i].Name = filepath.Base(w.Path)
		}
	}
	return trees
}

func plainTrees(sessions []session.Session) []Tree {
	var trees []Tree
	index := map[string]int{}
	for _, s := range sessions {
		cwd := filepath.Clean(s.Cwd)
		i, ok := index[cwd]
		if !ok {
			i = len(trees)
			index[cwd] = i
			trees = append(trees, Tree{Repo: s.Repo, Path: cwd, Branch: s.Branch})
		}
		trees[i].Sessions = append(trees[i].Sessions, s)
	}
	return trees
}
