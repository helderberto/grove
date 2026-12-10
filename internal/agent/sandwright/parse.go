package sandwright

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/helderberto/grove/internal/session"
)

const (
	formatVersion = 1
	promptLength  = 200
)

type run struct {
	Version   int    `json:"version"`
	Status    string `json:"status"`
	Agent     string `json:"agent"`
	Session   string `json:"session"`
	Worktree  string `json:"worktree"`
	Branch    string `json:"branch"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updatedAt"`
}

func parseFile(path string) (session.Session, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return session.Session{}, false, err
	}
	var r run
	if err := json.Unmarshal(raw, &r); err != nil {
		return session.Session{}, false, fmt.Errorf("parse run file: %w", err)
	}
	if r.Version != formatVersion {
		return session.Session{}, false, fmt.Errorf("unknown run file version %d", r.Version)
	}
	if r.Agent == "" || r.Session == "" || r.Worktree == "" {
		return session.Session{}, false, nil
	}
	updated, _ := time.Parse(time.RFC3339, r.UpdatedAt)
	return session.Session{
		Agent:       r.Agent,
		ID:          r.Session,
		Cwd:         r.Worktree,
		Branch:      r.Branch,
		LastActive:  updated,
		FirstPrompt: session.CollapseText(r.Title, promptLength),
		Run:         r.Status,
	}, true, nil
}
