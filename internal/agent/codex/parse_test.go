package codex

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFileSource(t *testing.T) {
	cases := []struct {
		source string
		want   bool
	}{
		{`,"source":"cli"`, true},
		{`,"source":"exec"`, false},
		{`,"source":"vscode"`, false},
		{`,"source":{"subagent":"review"}`, false},
		{``, false},
	}
	for _, c := range cases {
		path := filepath.Join(t.TempDir(), "rollout-x.jsonl")
		body := `{"timestamp":"2026-01-01T00:00:00Z","type":"session_meta","payload":{"id":"s1","cwd":"/c"` + c.source + `}}` + "\n" +
			`{"timestamp":"2026-01-01T00:00:01Z","type":"event_msg","payload":{"type":"user_message","message":"hi"}}` + "\n"
		require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
		_, ok := parseFile(path)
		assert.Equal(t, c.want, ok, "source %q", c.source)
	}
}

func TestParseFileTruncatedLastLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rollout-x.jsonl")
	body := `{"timestamp":"2026-01-01T00:00:00Z","type":"session_meta","payload":{"id":"s1","cwd":"/c","source":"cli"}}` + "\n" +
		`{"timestamp":"2026-01-01T00:00:01Z","type":"event_msg","payload":{"type":"user_message","message":"hi"}}` + "\n" +
		`{"timestamp":"2026-01-01T00:09`
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	s, ok := parseFile(path)
	require.True(t, ok)
	assert.Equal(t, 1, s.LastActive.Second())
}
