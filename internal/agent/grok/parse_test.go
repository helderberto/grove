package grok

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListable(t *testing.T) {
	yes, no := true, false
	cases := []struct {
		kind   string
		hidden *bool
		want   bool
	}{
		{"", nil, true},
		{"fork", nil, true},
		{"worktree", nil, true},
		{"headless", nil, false},
		{"subagent", nil, false},
		{"subagent_fork", nil, false},
		{"subagent_resume", nil, false},
		{"subagent", &no, true},
		{"", &yes, false},
	}
	for _, c := range cases {
		if got := listable(summary{Kind: c.kind, Hidden: c.hidden}); got != c.want {
			t.Errorf("%q %v: got %v", c.kind, c.hidden, got)
		}
	}
}

func TestFirstPromptHugeLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "updates.jsonl")
	huge := `{"params":{"update":{"sessionUpdate":"agent_message_chunk","blob":"` + strings.Repeat("x", 5<<20) + `"}}}`
	user := `{"params":{"update":{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"hi"}}}}`
	if err := os.WriteFile(path, []byte(huge+"\n"+user+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := firstPrompt(path); got != "hi" {
		t.Errorf("got %q", got)
	}
}

func TestFirstPromptMissingFile(t *testing.T) {
	if got := firstPrompt(filepath.Join(t.TempDir(), "nope")); got != "" {
		t.Errorf("got %q", got)
	}
}
