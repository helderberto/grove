package codex

import (
	"context"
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
		`{"type":"session_meta","payload":{"id":"id-1","cwd":"/r","source":"cli"}}`,
		`not json`,
		`{"type":"response_item","payload":{"type":"message","role":"user"}}`,
		`{"type":"event_msg","payload":{"type":"user_message","message":"fix the parser"}}`,
		`{"type":"event_msg","payload":{"type":"agent_message","message":"ok"}}`,
		`{"type":"event_msg","payload":{"type":"exec_command_end","message":"tool noise"}}`,
		`{"type":"event_msg","payload":{"type":"patch_apply_begin","changes":{"/r/b.go":{},"/r/a.go":{}}}}`,
	}, "\n")
	root := t.TempDir()
	dir := filepath.Join(root, "sessions", "2026", "01", "02")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "rollout-2026-01-02T10-00-00-id-1.jsonl"), []byte(body), 0o600))

	got, err := New(root).Transcript(t.Context(), session.Session{ID: "id-1"})
	require.NoError(t, err)
	assert.Equal(t, "user: fix the parser\nassistant: ok\nfiles touched: /r/a.go, /r/b.go\n", got)
}

func TestTranscriptErrors(t *testing.T) {
	t.Parallel()
	_, err := New(t.TempDir()).Transcript(t.Context(), session.Session{ID: "nope"})
	require.Error(t, err)

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	root := t.TempDir()
	dir := filepath.Join(root, "sessions", "2026", "01", "02")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "rollout-x-id-2.jsonl"), []byte("{}\n"), 0o600))
	_, err = New(root).Transcript(canceled, session.Session{ID: "id-2"})
	require.ErrorIs(t, err, context.Canceled)
}
