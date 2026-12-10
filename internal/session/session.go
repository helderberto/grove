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

type Session struct {
	Agent       string
	ID          string
	Cwd         string
	Branch      string
	LastActive  time.Time
	Title       string
	FirstPrompt string
	LastPrompt  string
	Repo        string
	Worktree    string
	Status      Status
	Run         string
	Files       []string
	Text        string
}

func (s Session) NeedsYou() bool {
	return s.Run == "blocked" || s.Run == "failed"
}

func New(s Session) Session {
	return NewResolver().New(s)
}

func RepoWorktree(cwd string) (string, string) {
	for _, marker := range worktreeMarkers {
		if before, after, ok := strings.Cut(cwd, marker); ok {
			name, _, _ := strings.Cut(after, "/")
			return filepath.Base(before), name
		}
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
		if list[i].NeedsYou() != list[j].NeedsYou() {
			return list[i].NeedsYou()
		}
		return list[i].LastActive.After(list[j].LastActive)
	})
}

func CollapseText(s string, limit int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > limit {
		r = r[:limit]
	}
	return string(r)
}
