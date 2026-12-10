package session

import (
	"os"
	"path/filepath"
	"strings"
)

var worktreeMarkers = []string{"/.claude/worktrees/", "/.sandcastle/worktrees/", "/.sandwright/worktrees/"}

type checkout struct {
	repo, worktree string
	found          bool
}

type Resolver struct {
	cache map[string]checkout
}

func NewResolver() *Resolver {
	return &Resolver{cache: map[string]checkout{}}
}

func (r *Resolver) New(s Session) Session {
	s.Status = StatusFor(s.Cwd)
	if s.Status == StatusLive {
		if c := r.lookup(filepath.Clean(s.Cwd)); c.found {
			s.Repo, s.Worktree = c.repo, c.worktree
			return s
		}
	}
	s.Repo, s.Worktree = RepoWorktree(s.Cwd)
	return s
}

func (r *Resolver) lookup(dir string) checkout {
	if c, ok := r.cache[dir]; ok {
		return c
	}
	c, ok := readGit(dir)
	if !ok {
		if parent := filepath.Dir(dir); parent != dir {
			c = r.lookup(parent)
		}
	}
	r.cache[dir] = c
	return c
}

func readGit(dir string) (checkout, bool) {
	path := filepath.Join(dir, ".git")
	info, err := os.Stat(path)
	if err != nil {
		return checkout{}, false
	}
	if info.IsDir() {
		return checkout{repo: filepath.Base(dir), found: true}, true
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return checkout{}, false
	}
	gitdir, ok := strings.CutPrefix(strings.TrimSpace(string(raw)), "gitdir:")
	if !ok {
		return checkout{repo: filepath.Base(dir), found: true}, true
	}
	gitdir = strings.TrimSpace(gitdir)
	if !filepath.IsAbs(gitdir) {
		gitdir = filepath.Join(dir, gitdir)
	}
	main, ok := mainGitDir(gitdir)
	if !ok {
		return checkout{repo: filepath.Base(dir), found: true}, true
	}
	return checkout{repo: repoName(main), worktree: filepath.Base(dir), found: true}, true
}

func mainGitDir(gitdir string) (string, bool) {
	parent := filepath.Dir(gitdir)
	if filepath.Base(parent) != "worktrees" {
		return "", false
	}
	return filepath.Dir(parent), true
}

func repoName(gitDir string) string {
	if filepath.Base(gitDir) == ".git" {
		return filepath.Base(filepath.Dir(gitDir))
	}
	return strings.TrimSuffix(filepath.Base(gitDir), ".git")
}
