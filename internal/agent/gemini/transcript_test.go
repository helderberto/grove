package gemini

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
		`{"sessionId":"aaaa1111-0000","projectHash":"h"}`,
		`not json`,
		`{"type":"user","content":[{"text":"<session_context>setup</session_context>"}]}`,
		`{"type":"user","content":[{"text":"fix the parser"}]}`,
		`{"type":"gemini","content":"ok"}`,
		`{"type":"info","content":"noise"}`,
		`{"$set":{"lastUpdated":"2026-01-02T10:05:00Z"}}`,
	}, "\n")
	root := t.TempDir()
	dir := filepath.Join(root, "tmp", "repo", "chats")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "session-2026-01-02T10-00-aaaa1111.jsonl"), []byte(body), 0o600))

	got, err := New(root).Transcript(t.Context(), session.Session{ID: "aaaa1111-0000"})
	require.NoError(t, err)
	assert.Equal(t, "user: fix the parser\nassistant: ok\n", got)

	_, err = New(root).Transcript(t.Context(), session.Session{ID: "zzzz9999"})
	require.Error(t, err)
}
