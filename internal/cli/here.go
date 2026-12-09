package cli

import (
	"context"
	"path/filepath"

	"github.com/helderberto/grove/internal/git"
	"github.com/helderberto/grove/internal/session"
)

type hereEnv struct {
	cwd       string
	worktrees git.Lister
}

func here(ctx context.Context, list []session.Session, env hereEnv) []session.Session {
	trees, err := env.worktrees(ctx, env.cwd)
	if err != nil || len(trees) == 0 {
		trees = []git.Worktree{{Path: filepath.Clean(env.cwd)}}
	}
	var out []session.Session
	for _, s := range list {
		if git.Owner(trees, filepath.Clean(s.Cwd)) != "" {
			out = append(out, s)
		}
	}
	return out
}
