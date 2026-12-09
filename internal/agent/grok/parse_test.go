package grok

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		assert.Equal(t, c.want, listable(summary{Kind: c.kind, Hidden: c.hidden}), "kind %q hidden %v", c.kind, c.hidden)
	}
}

func TestFirstPromptHugeLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "updates.jsonl")
	huge := `{"params":{"update":{"sessionUpdate":"agent_message_chunk","blob":"` + strings.Repeat("x", 5<<20) + `"}}}`
	user := `{"params":{"update":{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"hi"}}}}`
	require.NoError(t, os.WriteFile(path, []byte(huge+"\n"+user+"\n"), 0o600))
	assert.Equal(t, "hi", firstPrompt(path))
}

func TestFirstPromptMissingFile(t *testing.T) {
	assert.Empty(t, firstPrompt(filepath.Join(t.TempDir(), "nope")))
}
