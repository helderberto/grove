package gemini

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessions(t *testing.T) {
	list, err := New("testdata").Sessions()
	require.NoError(t, err)
	got := map[string]session.Session{}
	for _, s := range list {
		got[s.ID] = s
	}
	require.Len(t, got, 2)

	a := got["aaaa1111-0000-0000-0000-000000000001"]
	assert.Equal(t, "gemini", a.Agent)
	assert.Equal(t, "/synthetic/repo-one", a.Cwd)
	assert.Equal(t, "repo-one", a.Repo)
	assert.Empty(t, a.Branch)
	assert.Equal(t, session.StatusGone, a.Status)
	assert.Equal(t, "fix the parser please", a.FirstPrompt)
	assert.Equal(t, "fix the parser please ok", a.Text)
	assert.WithinDuration(t, time.Date(2026, 1, 2, 10, 5, 0, 0, time.UTC), a.LastActive, 0)

	c := got["cccc3333"]
	assert.Equal(t, "/synthetic/repo-three", c.Cwd, "projects.json fallback")
	assert.Equal(t, "hello world", c.FirstPrompt, "projects.json fallback")
	assert.WithinDuration(t, time.Date(2026, 2, 1, 9, 30, 0, 0, time.UTC), c.LastActive, 0)
	assert.Equal(t, "cccc3333", list[0].ID, "not sorted by recent")
}

func TestSessionsMissingRoot(t *testing.T) {
	list, err := New(filepath.Join(t.TempDir(), "nope")).Sessions()
	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestSessionsMtimeFallback(t *testing.T) {
	root := t.TempDir()
	cwd := t.TempDir()
	chats := filepath.Join(root, "tmp", "slug", "chats")
	require.NoError(t, os.MkdirAll(chats, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "tmp", "slug", ".project_root"), []byte(cwd), 0o600))
	file := filepath.Join(chats, "session-x-s1.jsonl")
	body := `{"sessionId":"s1"}` + "\n" + `{"type":"user","content":"hi"}` + "\n"
	require.NoError(t, os.WriteFile(file, []byte(body), 0o600))
	mtime := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, os.Chtimes(file, mtime, mtime))
	list, err := New(root).Sessions()
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.WithinDuration(t, mtime, list[0].LastActive, 0)
	assert.Equal(t, session.StatusLive, list[0].Status)
}

func TestDefaultRoot(t *testing.T) {
	t.Setenv("GEMINI_CLI_HOME", "/synthetic/home")
	got, err := DefaultRoot()
	require.NoError(t, err)
	assert.Equal(t, "/synthetic/home/.gemini", got)
	t.Setenv("GEMINI_CLI_HOME", "")
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	got, err = DefaultRoot()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(home, ".gemini"), got)
}

func TestResumeCmd(t *testing.T) {
	got := New("x").ResumeCmd(session.Session{ID: "abc"})
	assert.Equal(t, []string{"gemini", "--resume", "abc"}, got)
}

func TestName(t *testing.T) {
	assert.Equal(t, "gemini", New("x").Name())
}
