package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTranscript(t *testing.T) {
	t.Parallel()
	body := strings.Join([]string{
		`{"type":"user","cwd":"/r","message":{"content":"Fix the Parser"}}`,
		`not json`,
		`{"type":"user","isMeta":true,"message":{"content":"meta noise"}}`,
		`{"type":"user","isSidechain":true,"message":{"content":"side noise"}}`,
		`{"type":"attachment","message":{"content":"attachment noise"}}`,
		`{"type":"assistant","message":{"content":[{"type":"text","text":"Reading Config"},{"type":"tool_use","name":"Edit","input":{"file_path":"/r/a.go"}},{"type":"tool_use","name":"Read","input":{"file_path":"/r/read.go"}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"result noise"}]}}`,
	}, "\n")
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "proj"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(root, "proj", "abc.jsonl"), []byte(body), 0o600))

	got, err := New(root).Transcript(t.Context(), session.Session{ID: "abc"})
	require.NoError(t, err)
	assert.Equal(t, "user: Fix the Parser\nassistant: Reading Config\nfiles touched: /r/a.go\n", got)
}

func TestTranscriptMissing(t *testing.T) {
	t.Parallel()
	_, err := New(t.TempDir()).Transcript(t.Context(), session.Session{ID: "nope"})
	require.Error(t, err)
}
