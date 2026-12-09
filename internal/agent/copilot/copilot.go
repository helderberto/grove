package copilot

import (
	"os"
	"path/filepath"

	"github.com/helderberto/grove/internal/session"
)

const name = "copilot"

type Copilot struct {
	root string
}

func New(root string) *Copilot {
	return &Copilot{root: root}
}

func DefaultRoot() (string, error) {
	if dir := os.Getenv("COPILOT_HOME"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".copilot"), nil
}

func (c *Copilot) Name() string { return name }

func (c *Copilot) ResumeCmd(s session.Session) []string {
	return []string{name, "--resume=" + s.ID}
}

func (c *Copilot) Sessions() ([]session.Session, error) {
	dirs, err := filepath.Glob(filepath.Join(c.root, "session-state", "*"))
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
