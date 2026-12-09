package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/helderberto/grove/internal/session"
)

func (c *Codex) Transcript(ctx context.Context, s session.Session) (string, error) {
	matches, err := filepath.Glob(filepath.Join(c.root, "sessions", "*", "*", "*", "rollout-*-"+s.ID+".jsonl"))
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
		if json.Unmarshal(sc.Bytes(), &l) != nil || l.Type != typeEventMsg {
			continue
		}
		switch l.Payload.Type {
		case typeUserMessage:
			t.Add("user", l.Payload.Message)
		case typeAgentMsg:
			t.Add("assistant", l.Payload.Message)
		case typePatchBegin:
			for _, p := range slices.Sorted(maps.Keys(l.Payload.Changes)) {
				t.AddFile(p)
			}
		}
	}
	return t.String(), sc.Err()
}
