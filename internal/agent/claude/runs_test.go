package claude

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeJob(t *testing.T, root, id, body string) {
	t.Helper()
	dir := filepath.Join(root, id)
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "state.json"), []byte(body), 0o600))
}

func TestLoadRuns(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeJob(t, root, "a", `{"sessionId":"aaaa","state":"done"}`)
	writeJob(t, root, "b", `{"sessionId":"bbbb"}`)
	writeJob(t, root, "c", `{"state":"done"}`)
	writeJob(t, root, "d", `nope`)
	assert.Equal(t, map[string]string{"aaaa": "background, done", "bbbb": "background"}, loadRuns(root))
	assert.Empty(t, loadRuns(""))
	assert.Empty(t, loadRuns(filepath.Join(root, "missing")))
}

func TestSessionsRuns(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeJob(t, root, "aaaa1111", `{"sessionId":"aaaa1111","state":"stopped"}`)
	got, err := New("testdata").WithJobs(root).Sessions()
	require.NoError(t, err)
	m := byID(t, got)
	assert.Equal(t, "background, stopped", m["aaaa1111"].Run)
	assert.Empty(t, m["bbbb2222"].Run)
}
