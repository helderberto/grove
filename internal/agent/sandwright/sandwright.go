package sandwright

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/helderberto/grove/internal/session"
)

const name = "sandwright"

type Sandwright struct {
	root string
	log  *slog.Logger
}

func New(root string, log *slog.Logger) *Sandwright {
	return &Sandwright{root: root, log: log}
}

func DefaultRoot() (string, error) {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return filepath.Join(dir, name), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", name), nil
}

func (w *Sandwright) Name() string { return name }

// ResumeCmd is unused: a run's session names its own agent, which resumes it.
func (w *Sandwright) ResumeCmd(session.Session) []string { return nil }

func (w *Sandwright) Sessions() ([]session.Session, error) {
	files, err := filepath.Glob(filepath.Join(w.root, "runs", "*.json"))
	if err != nil {
		return nil, err
	}
	resolver := session.NewResolver()
	var out []session.Session
	for _, f := range files {
		s, ok, err := parseFile(f)
		if err != nil {
			w.log.Warn("skip sandwright run", "file", f, "err", err)
			continue
		}
		if ok {
			out = append(out, resolver.New(s))
		}
	}
	session.SortByRecent(out)
	return out, nil
}
