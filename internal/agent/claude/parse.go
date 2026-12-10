package claude

import (
	"bufio"
	"cmp"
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
	AITitle   string `json:"aiTitle"`
	AgentName string `json:"agentName"`
	Message   struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

var editTools = map[string]bool{"Edit": true, "Write": true, "MultiEdit": true, "NotebookEdit": true}

func carriesContext(t string) bool {
	return t == "user" || t == "assistant" || t == "attachment"
}

func parseFile(path string) (session.Session, bool) {
	f, err := os.Open(path)
	if err != nil {
		return session.Session{}, false
	}
	defer func() { _ = f.Close() }()

	var (
		s                  session.Session
		aiTitle, agentName string
	)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 256<<10), maxLine)
	for sc.Scan() {
		var l line
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		switch {
		case l.Type == "ai-title":
			aiTitle = cmp.Or(l.AITitle, aiTitle)
		case l.Type == "agent-name":
			agentName = cmp.Or(l.AgentName, agentName)
		case carriesContext(l.Type):
			apply(&s, l)
		}
	}
	s.Title = cmp.Or(agentName, aiTitle)
	if s.FirstPrompt == "" || s.Cwd == "" {
		return session.Session{}, false
	}
	if s.ID == "" {
		s.ID = strings.TrimSuffix(filepath.Base(path), ".jsonl")
	}
	s.Agent = name
	return s, true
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
	if l.Type == "attachment" {
		return
	}
	raw := l.Message.Content
	if l.Type == "assistant" && len(s.Text) >= session.MaxText && len(raw) > 0 && raw[0] == '"' {
		return
	}
	text, files := content(raw)
	if l.Type == "assistant" {
		for _, f := range files {
			s.AddFile(f)
		}
	}
	if l.Sidechain || l.Meta {
		return
	}
	s.AppendText(text)
	prompt := session.CollapseText(text, promptLength)
	if l.Type != "user" || prompt == "" {
		return
	}
	if s.FirstPrompt == "" {
		s.FirstPrompt = prompt
	}
	s.LastPrompt = prompt
}

func contentText(raw json.RawMessage) string {
	text, _ := content(raw)
	return text
}

func content(raw json.RawMessage) (string, []string) {
	if len(raw) > 0 && raw[0] == '"' {
		var str string
		if json.Unmarshal(raw, &str) == nil {
			return str, nil
		}
	}
	var blocks []struct {
		Type  string `json:"type"`
		Text  string `json:"text"`
		Name  string `json:"name"`
		Input struct {
			FilePath     string `json:"file_path"`
			NotebookPath string `json:"notebook_path"`
		} `json:"input"`
	}
	if json.Unmarshal(raw, &blocks) != nil {
		return "", nil
	}
	var parts, files []string
	for _, b := range blocks {
		switch {
		case b.Type == "text":
			parts = append(parts, b.Text)
		case b.Type == "tool_use" && editTools[b.Name]:
			files = append(files, b.Input.FilePath+b.Input.NotebookPath)
		}
	}
	return strings.Join(parts, " "), files
}
