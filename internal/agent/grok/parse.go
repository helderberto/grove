package grok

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
	maxLine          = 64 << 20
	promptLength     = 200
	userMessageChunk = "user_message_chunk"
)

type summary struct {
	Info struct {
		ID  string `json:"id"`
		Cwd string `json:"cwd"`
	} `json:"info"`
	UpdatedAt    time.Time  `json:"updated_at"`
	LastActiveAt *time.Time `json:"last_active_at"`
	Branch       string     `json:"head_branch"`
	Title        string     `json:"generated_title"`
	Hidden       *bool      `json:"hidden"`
	Kind         string     `json:"session_kind"`
}

type update struct {
	SessionUpdate string `json:"sessionUpdate"`
	Content       struct {
		Text string `json:"text"`
	} `json:"content"`
}

type updateLine struct {
	Update *update `json:"update"`
	Params struct {
		Update *update `json:"update"`
	} `json:"params"`
}

// Mirrors Summary::is_hidden in grok-build, plus headless `grok -p` one-shots.
func listable(s summary) bool {
	if s.Kind == "headless" {
		return false
	}
	if s.Hidden != nil {
		return !*s.Hidden
	}
	return !strings.HasPrefix(s.Kind, "subagent")
}

func parseDir(dir string) (session.Session, bool) {
	raw, err := os.ReadFile(filepath.Join(dir, "summary.json"))
	if err != nil {
		return session.Session{}, false
	}
	var sum summary
	if json.Unmarshal(raw, &sum) != nil || sum.Info.ID == "" || sum.Info.Cwd == "" || !listable(sum) {
		return session.Session{}, false
	}
	prompt := firstPrompt(filepath.Join(dir, "updates.jsonl"))
	if prompt == "" {
		prompt = session.CollapseText(sum.Title, promptLength)
	}
	if prompt == "" {
		return session.Session{}, false
	}
	active := sum.UpdatedAt
	if sum.LastActiveAt != nil {
		active = *sum.LastActiveAt
	}
	return session.New(session.Session{
		Agent:       name,
		ID:          sum.Info.ID,
		Cwd:         sum.Info.Cwd,
		Branch:      sum.Branch,
		LastActive:  active,
		FirstPrompt: prompt,
	}), true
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
		var l updateLine
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		u := l.Params.Update
		if u == nil {
			u = l.Update
		}
		if u == nil || u.SessionUpdate != userMessageChunk {
			continue
		}
		if text := session.CollapseText(u.Content.Text, promptLength); text != "" {
			return text
		}
	}
	return ""
}
