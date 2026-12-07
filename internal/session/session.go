package session

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Status string

const (
	StatusLive Status = "live"
	StatusGone Status = "gone"
)

const worktreeMarker = "/.claude/worktrees/"

type Session struct {
	Agent       string
	ID          string
	Cwd         string
	Branch      string
	LastActive  time.Time
	FirstPrompt string
	LastPrompt  string
	Repo        string
	Worktree    string
	Status      Status
}

func New(s Session) Session {
	s.Repo, s.Worktree = RepoWorktree(s.Cwd)
	s.Status = StatusFor(s.Cwd)
	return s
}

func RepoWorktree(cwd string) (string, string) {
	if i := strings.Index(cwd, worktreeMarker); i >= 0 {
		name, _, _ := strings.Cut(cwd[i+len(worktreeMarker):], "/")
		return filepath.Base(cwd[:i]), name
	}
	return filepath.Base(cwd), ""
}

func StatusFor(cwd string) Status {
	if info, err := os.Stat(cwd); err == nil && info.IsDir() {
		return StatusLive
	}
	return StatusGone
}

func SortByRecent(list []Session) {
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].LastActive.After(list[j].LastActive)
	})
}

func CollapseText(s string, max int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > max {
		r = r[:max]
	}
	return string(r)
}
