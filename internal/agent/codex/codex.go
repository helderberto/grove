package codex

import (
	"os"
	"path/filepath"

	"github.com/helderberto/grove/internal/session"
)

const name = "codex"

type Codex struct {
	root string
}

func New(codexHome string) *Codex {
	return &Codex{root: codexHome}
}

func DefaultRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return rootFrom(os.Getenv("CODEX_HOME"), home), nil
}

func rootFrom(env, home string) string {
	if info, err := os.Stat(env); env != "" && err == nil && info.IsDir() { //nolint:gosec // CODEX_HOME is a path the user sets on purpose
		return env
	}
	return filepath.Join(home, ".codex")
}

func (c *Codex) Name() string { return name }

func (c *Codex) ResumeCmd(s session.Session) []string {
	return []string{name, "resume", s.ID}
}

func (c *Codex) Sessions() ([]session.Session, error) {
	files, err := filepath.Glob(filepath.Join(c.root, "sessions", "*", "*", "*", "rollout-*.jsonl"))
	if err != nil {
		return nil, err
	}
	resolver := session.NewResolver()
	var out []session.Session
	for _, f := range files {
		if s, ok := parseFile(f); ok {
			out = append(out, resolver.New(s))
		}
	}
	session.SortByRecent(out)
	return out, nil
}
