package git

import (
	"context"
	"os/exec"
	"strings"
)

type Worktree struct {
	Path     string
	Branch   string
	Head     string
	Detached bool
	Prunable bool
}

func List(ctx context.Context, repo string) ([]Worktree, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", repo, "worktree", "list", "--porcelain").Output()
	if err != nil {
		return nil, err
	}
	return Parse(string(out)), nil
}

func Parse(porcelain string) []Worktree {
	var list []Worktree
	for block := range strings.SplitSeq(porcelain, "\n\n") {
		if w, ok := parseBlock(block); ok {
			list = append(list, w)
		}
	}
	return list
}

func parseBlock(block string) (Worktree, bool) {
	var w Worktree
	for line := range strings.SplitSeq(block, "\n") {
		key, value, _ := strings.Cut(line, " ")
		switch key {
		case "worktree":
			w.Path = value
		case "HEAD":
			w.Head = value
		case "branch":
			w.Branch = strings.TrimPrefix(value, "refs/heads/")
		case "detached":
			w.Detached = true
		case "prunable":
			w.Prunable = true
		}
	}
	return w, w.Path != ""
}
