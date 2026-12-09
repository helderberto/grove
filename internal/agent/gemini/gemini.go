package gemini

import (
	"os"
	"path/filepath"

	"github.com/helderberto/grove/internal/session"
)

const name = "gemini"

type Gemini struct {
	root string
}

func New(root string) *Gemini {
	return &Gemini{root: root}
}

func DefaultRoot() (string, error) {
	if home := os.Getenv("GEMINI_CLI_HOME"); home != "" {
		return filepath.Join(home, ".gemini"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gemini"), nil
}

func (g *Gemini) Name() string { return name }

func (g *Gemini) ResumeCmd(s session.Session) []string {
	return []string{name, "--resume", s.ID}
}

func (g *Gemini) Sessions() ([]session.Session, error) {
	files, err := filepath.Glob(filepath.Join(g.root, "tmp", "*", "chats", "session-*.jsonl"))
	if err != nil {
		return nil, err
	}
	roots := projectRoots(g.root)
	resolver := session.NewResolver()
	var out []session.Session
	for _, f := range files {
		slug := filepath.Base(filepath.Dir(filepath.Dir(f)))
		cwd := roots.cwd(slug)
		if cwd == "" {
			continue
		}
		if s, ok := parseFile(f); ok {
			s.Cwd = cwd
			out = append(out, resolver.New(s))
		}
	}
	session.SortByRecent(out)
	return out, nil
}
