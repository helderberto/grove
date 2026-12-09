package cli

import (
	"context"
	"fmt"

	"github.com/helderberto/grove/internal/git"
	"github.com/helderberto/grove/internal/session"
)

type DashResult struct {
	Session *session.Session
	Search  bool
}

func dash(ctx context.Context, list []session.Session, opts PickOptions, env Env) int {
	trees := git.Trees(ctx, filterGone(list, opts.ShowGone), env.Worktrees)
	res, err := env.Dash(trees, opts)
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 1
	}
	if res.Search {
		return pick(list, opts, env)
	}
	if res.Session == nil {
		return 0
	}
	return resume(*res.Session, env)
}
