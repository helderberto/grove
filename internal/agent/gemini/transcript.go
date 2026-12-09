package gemini

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/helderberto/grove/internal/session"
)

const shortIDLength = 8

func (g *Gemini) Transcript(ctx context.Context, s session.Session) (string, error) {
	short := s.ID[:min(len(s.ID), shortIDLength)]
	matches, err := filepath.Glob(filepath.Join(g.root, "tmp", "*", "chats", "session-*-"+short+".jsonl"))
	if err != nil {
		return "", err
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("session file for %s not found", s.ID)
	}
	f, err := os.Open(matches[0])
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	var t session.Transcript
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 256<<10), maxLine)
	for sc.Scan() {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		var l line
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		text := contentText(l.Content)
		switch {
		case l.Type == "gemini":
			t.Add("assistant", text)
		case l.Type == "user" && !ignoredUserContent(text):
			t.Add("user", text)
		}
	}
	return t.String(), sc.Err()
}
