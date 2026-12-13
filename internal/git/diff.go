package git

import (
	"context"
	"os/exec"
)

func DiffCmd(ctx context.Context, dir string) *exec.Cmd {
	return exec.CommandContext(ctx, "git", "-C", dir, "diff", "HEAD")
}
