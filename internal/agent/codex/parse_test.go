package codex

import (
	"os"
	"path/filepath"
	"testing"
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
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, ok := parseFile(path); ok != c.want {
			t.Errorf("source %q: got %v", c.source, ok)
		}
	}
}

func TestParseFileTruncatedLastLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rollout-x.jsonl")
	body := `{"timestamp":"2026-01-01T00:00:00Z","type":"session_meta","payload":{"id":"s1","cwd":"/c","source":"cli"}}` + "\n" +
		`{"timestamp":"2026-01-01T00:00:01Z","type":"event_msg","payload":{"type":"user_message","message":"hi"}}` + "\n" +
		`{"timestamp":"2026-01-01T00:09`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	s, ok := parseFile(path)
	if !ok || s.LastActive.Second() != 1 {
		t.Errorf("got %+v %v", s, ok)
	}
}
