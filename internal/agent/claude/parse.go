package claude

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/helderberto/grove/internal/session"
)

const (
	maxLine      = 64 << 20
	promptLength = 200
)

type line struct {
	Type      string `json:"type"`
	Cwd       string `json:"cwd"`
	Branch    string `json:"gitBranch"`
	SessionID string `json:"sessionId"`
	Timestamp string `json:"timestamp"`
	Sidechain bool   `json:"isSidechain"`
	Meta      bool   `json:"isMeta"`
	Message   struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

func carriesContext(t string) bool {
	return t == "user" || t == "assistant" || t == "attachment"
}

func parseFile(path string) (session.Session, bool) {
	f, err := os.Open(path)
	if err != nil {
		return session.Session{}, false
	}
	defer func() { _ = f.Close() }()

	var s session.Session
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 256<<10), maxLine)
	for sc.Scan() {
		var l line
		if json.Unmarshal(sc.Bytes(), &l) != nil || !carriesContext(l.Type) {
			continue
		}
		apply(&s, l)
	}
	if s.FirstPrompt == "" || s.Cwd == "" {
		return session.Session{}, false
	}
	if s.ID == "" {
		s.ID = strings.TrimSuffix(filepath.Base(path), ".jsonl")
	}
	s.Agent = name
	return session.New(s), true
}

func apply(s *session.Session, l line) {
	if s.Cwd == "" {
		s.Cwd = l.Cwd
	}
	if s.ID == "" {
		s.ID = l.SessionID
	}
	if l.Branch != "" {
		s.Branch = l.Branch
	}
	if t, err := time.Parse(time.RFC3339, l.Timestamp); err == nil && t.After(s.LastActive) {
		s.LastActive = t
	}
	if l.Type != "user" || l.Sidechain || l.Meta {
		return
	}
	prompt := session.CollapseText(contentText(l.Message.Content), promptLength)
	if prompt == "" {
		return
	}
	if s.FirstPrompt == "" {
		s.FirstPrompt = prompt
	}
	s.LastPrompt = prompt
}

func contentText(raw json.RawMessage) string {
	var str string
	if json.Unmarshal(raw, &str) == nil {
		return str
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &blocks) != nil {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		if b.Type == "text" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, " ")
}
