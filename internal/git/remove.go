package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func RemoveArgs(t Tree) ([]string, error) {
	if t.Name == "" || t.Main == "" || t.Path == t.Main {
		return nil, fmt.Errorf("refusing to remove %s: not a linked worktree", t.Path)
	}
	return []string{"-C", t.Main, "worktree", "remove", t.Path}, nil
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
