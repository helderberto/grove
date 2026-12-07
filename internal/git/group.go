package git

import (
	"path/filepath"
	"strings"

	"github.com/helderberto/grove/internal/session"
)

func GroupByWorktree(worktrees []Worktree, sessions []session.Session) map[string][]session.Session {
	groups := map[string][]session.Session{}
	for _, s := range sessions {
		key := owner(worktrees, filepath.Clean(s.Cwd))
		groups[key] = append(groups[key], s)
	}
	return groups
}

// Linked worktrees can live inside the main one, so the deepest match wins.
func owner(worktrees []Worktree, cwd string) string {
	best := ""
	for _, w := range worktrees {
		if contains(w.Path, cwd) && len(w.Path) > len(best) {
			best = w.Path
		}
	}
	return best
}

func contains(dir, path string) bool {
	return path == dir || strings.HasPrefix(path, dir+string(filepath.Separator))
}
