package copilot

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFirstPrompt(t *testing.T) {
	cases := map[string]string{
		"normal":    `{"type":"user.message","data":{"content":"hi"}}`,
		"malformed": "{oops\n" + `{"type":"user.message","data":{"content":"after bad"}}`,
		"other":     `{"type":"assistant.message","data":{"content":"no"}}`,
		"empty":     `{"type":"user.message","data":{"content":"  "}}` + "\n" + `{"type":"user.message","data":{"content":"next"}}`,
	}
	want := map[string]string{"normal": "hi", "malformed": "after bad", "other": "", "empty": "next"}
	for name, body := range cases {
		path := filepath.Join(t.TempDir(), "events.jsonl")
		if err := os.WriteFile(path, []byte(body+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := firstPrompt(path); got != want[name] {
			t.Errorf("%s: got %q want %q", name, got, want[name])
		}
	}
}

func TestFirstPromptMissingFile(t *testing.T) {
	if got := firstPrompt(filepath.Join(t.TempDir(), "none")); got != "" {
		t.Errorf("got %q", got)
	}
}
