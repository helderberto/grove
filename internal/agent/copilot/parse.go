package copilot

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/helderberto/grove/internal/session"
)

const (
	maxLine      = 64 << 20
	promptLength = 200
)

type workspace struct {
	ID        string `yaml:"id"`
	Cwd       string `yaml:"cwd"`
	Branch    string `yaml:"branch"`
	Name      string `yaml:"name"`
	CreatedAt string `yaml:"created_at"`
	UpdatedAt string `yaml:"updated_at"`
}

type event struct {
	Type string `json:"type"`
	Data struct {
		Content string `json:"content"`
	} `json:"data"`
}

func parseDir(dir string) (session.Session, bool) {
	raw, err := os.ReadFile(filepath.Join(dir, "workspace.yaml"))
	if err != nil {
		return session.Session{}, false
	}
	var w workspace
	if yaml.Unmarshal(raw, &w) != nil || w.Cwd == "" {
		return session.Session{}, false
	}
	prompt := firstPrompt(filepath.Join(dir, "events.jsonl"))
	if prompt == "" {
		prompt = session.CollapseText(w.Name, promptLength)
	}
	if prompt == "" {
		return session.Session{}, false
	}
	if w.ID == "" {
		w.ID = filepath.Base(dir)
	}
	return session.New(session.Session{
		Agent:       name,
		ID:          w.ID,
		Cwd:         w.Cwd,
		Branch:      w.Branch,
		LastActive:  lastActive(w),
		FirstPrompt: prompt,
	}), true
}

func lastActive(w workspace) time.Time {
	for _, v := range []string{w.UpdatedAt, w.CreatedAt} {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return t
		}
	}
	return time.Time{}
}

func firstPrompt(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 256<<10), maxLine)
	for sc.Scan() {
		var e event
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Type != "user.message" {
			continue
		}
		if p := session.CollapseText(e.Data.Content, promptLength); p != "" {
			return p
		}
	}
	return ""
}
