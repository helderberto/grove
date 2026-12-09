package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

const claudeWorktrees = "/.claude/worktrees/"

func RemoveArgs(t Tree) ([]string, error) {
	i := strings.Index(t.Path, claudeWorktrees)
	if t.Name == "" || i < 0 || strings.Trim(t.Path[i+len(claudeWorktrees):], "/") == "" {
		return nil, fmt.Errorf("refusing to remove %s: not a worktree under .claude/worktrees", t.Path)
	}
	return []string{"-C", t.Path[:i], "worktree", "remove", t.Path}, nil
}

func Remove(ctx context.Context, t Tree) error {
	args, err := RemoveArgs(t)
	if err != nil {
		return err
	}
	out, err := exec.CommandContext(ctx, "git", args...).CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return errors.New(msg)
		}
		return err
	}
	return nil
}

func Dirty(ctx context.Context, path string) bool {
	out, err := exec.CommandContext(ctx, "git", "-C", path, "status", "--porcelain").Output()
	return err == nil && len(strings.TrimSpace(string(out))) > 0
}
