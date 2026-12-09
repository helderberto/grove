package gemini

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"time"

	"github.com/helderberto/grove/internal/session"
)

const (
	maxLine      = 64 << 20
	promptLength = 200
)

type line struct {
	SessionID   string          `json:"sessionId"`
	LastUpdated string          `json:"lastUpdated"`
	Type        string          `json:"type"`
	Content     json.RawMessage `json:"content"`
	Set         struct {
		LastUpdated string `json:"lastUpdated"`
	} `json:"$set"`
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
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		apply(&s, l)
	}
	if s.ID == "" || s.FirstPrompt == "" {
		return session.Session{}, false
	}
	if s.LastActive.IsZero() {
		if info, err := f.Stat(); err == nil {
			s.LastActive = info.ModTime()
		}
	}
	s.Agent = name
	return s, true
}

func apply(s *session.Session, l line) {
	if s.ID == "" {
		s.ID = l.SessionID
	}
	for _, ts := range []string{l.LastUpdated, l.Set.LastUpdated} {
		if t, err := time.Parse(time.RFC3339, ts); err == nil && t.After(s.LastActive) {
			s.LastActive = t
		}
	}
	switch l.Type {
	case "gemini":
		s.AppendText(contentText(l.Content))
	case "user":
		text := contentText(l.Content)
		if ignoredUserContent(text) {
			return
		}
		s.AppendText(text)
		if s.FirstPrompt == "" {
			s.FirstPrompt = session.CollapseText(text, promptLength)
		}
	}
}

func ignoredUserContent(text string) bool {
	text = strings.TrimSpace(text)
	return text == "" || strings.HasPrefix(text, "<session_context>")
}

func contentText(raw json.RawMessage) string {
	var str string
	if json.Unmarshal(raw, &str) == nil {
		return str
	}
	var parts []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return ""
	}
	var texts []string
	for _, p := range parts {
		if p.Text != "" {
			texts = append(texts, p.Text)
		}
	}
	return strings.Join(texts, " ")
}
