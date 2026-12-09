package copilot

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		require.NoError(t, os.WriteFile(path, []byte(body+"\n"), 0o600))
		assert.Equal(t, want[name], firstPrompt(path), "case %s", name)
	}
}

func TestFirstPromptMissingFile(t *testing.T) {
	assert.Empty(t, firstPrompt(filepath.Join(t.TempDir(), "none")))
}
