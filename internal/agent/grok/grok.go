package grok

import (
	"os"
	"path/filepath"

	"github.com/helderberto/grove/internal/session"
)

const name = "grok"

type Grok struct {
	root string
}

func New(grokHome string) *Grok {
	return &Grok{root: grokHome}
}

func DefaultRoot() (string, error) {
	if dir := os.Getenv("GROK_HOME"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".grok"), nil
}

func (g *Grok) Name() string { return name }

func (g *Grok) ResumeCmd(s session.Session) []string {
	return []string{name, "--resume", s.ID}
}

func (g *Grok) Sessions() ([]session.Session, error) {
	dirs, err := filepath.Glob(filepath.Join(g.root, "sessions", "*", "*"))
	if err != nil {
		return nil, err
	}
	resolver := session.NewResolver()
	var out []session.Session
	for _, dir := range dirs {
		if s, ok := parseDir(dir); ok {
			out = append(out, resolver.New(s))
		}
	}
	session.SortByRecent(out)
	return out, nil
}
