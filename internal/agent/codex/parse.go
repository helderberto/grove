package codex

import (
	"bufio"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/helderberto/grove/internal/session"
)

const (
	maxLine         = 64 << 20
	promptLength    = 200
	interactiveCLI  = "cli"
	typeSessionMeta = "session_meta"
	typeEventMsg    = "event_msg"
	typeUserMessage = "user_message"
	typeAgentMsg    = "agent_message"
	typePatchBegin  = "patch_apply_begin"
)

type line struct {
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Payload   struct {
		Type    string                     `json:"type"`
		ID      string                     `json:"id"`
		Cwd     string                     `json:"cwd"`
		Source  json.RawMessage            `json:"source"`
		Message string                     `json:"message"`
		Changes map[string]json.RawMessage `json:"changes"`
		Git     struct {
			Branch string `json:"branch"`
		} `json:"git"`
	} `json:"payload"`
}

func parseFile(path string) (session.Session, bool) {
	f, err := os.Open(path)
	if err != nil {
		return session.Session{}, false
	}
	defer func() { _ = f.Close() }()

	var (
		s           session.Session
		interactive bool
		last        string
	)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 256<<10), maxLine)
	for sc.Scan() {
		var l line
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		last = l.Timestamp
		if l.Type == typeSessionMeta && s.ID == "" {
			s.ID, s.Cwd, s.Branch = l.Payload.ID, l.Payload.Cwd, l.Payload.Git.Branch
			interactive = string(l.Payload.Source) == `"`+interactiveCLI+`"`
		}
		if l.Type != typeEventMsg {
			continue
		}
		switch l.Payload.Type {
		case typeUserMessage:
			if s.FirstPrompt == "" {
				s.FirstPrompt = session.CollapseText(l.Payload.Message, promptLength)
			}
			s.AppendText(l.Payload.Message)
		case typeAgentMsg:
			s.AppendText(l.Payload.Message)
		case typePatchBegin:
			for _, p := range slices.Sorted(maps.Keys(l.Payload.Changes)) {
				s.AddFile(p)
			}
		}
	}
	if !interactive || s.ID == "" || s.Cwd == "" || s.FirstPrompt == "" {
		return session.Session{}, false
	}
	s.LastActive = lastActive(last, f)
	s.Agent = name
	return s, true
}

func lastActive(ts string, f *os.File) time.Time {
	if t, err := time.Parse(time.RFC3339, ts); err == nil {
		return t
	}
	if info, err := f.Stat(); err == nil {
		return info.ModTime()
	}
	return time.Time{}
}
