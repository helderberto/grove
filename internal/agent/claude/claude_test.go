package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func byID(t *testing.T, list []session.Session) map[string]session.Session {
	t.Helper()
	m := map[string]session.Session{}
	for _, s := range list {
		m[s.ID] = s
	}
	return m
}

func TestSessions(t *testing.T) {
	list, err := New("testdata").Sessions()
	require.NoError(t, err)
	got := byID(t, list)
	require.Len(t, got, 4, "no-prompt skipped")

	a := got["aaaa1111"]
	assert.Equal(t, "claude", a.Agent)
	assert.Equal(t, "/synthetic/repo-one/.claude/worktrees/feat-x", a.Cwd)
	assert.Equal(t, "repo-one", a.Repo)
	assert.Equal(t, "feat-x", a.Worktree)
	assert.Equal(t, session.StatusGone, a.Status)
	assert.Equal(t, "feat-y", a.Branch, "branch should be the latest")
	assert.Equal(t, "fix the parser please second block", a.FirstPrompt)
	assert.WithinDuration(t, time.Date(2026, 1, 2, 10, 5, 0, 0, time.UTC), a.LastActive, 0)

	b := got["bbbb2222"]
	assert.Equal(t, "hello world", b.FirstPrompt)
	assert.Empty(t, b.Worktree)
	assert.Equal(t, "repo-two", b.Repo)
	assert.WithinDuration(t, time.Date(2026, 2, 1, 9, 0, 0, 0, time.UTC), b.LastActive, 0, "attachment lines count for activity")

	assert.Len(t, []rune(got["dddd4444"].FirstPrompt), 200, "truncate")
}

func TestFirstAndLastPrompt(t *testing.T) {
	list, err := New("testdata").Sessions()
	require.NoError(t, err)
	got := byID(t, list)
	cases := []struct {
		id, first, last string
	}{
		{"eeee5555", "first ask", "third ask"},
		{"aaaa1111", "fix the parser please second block", "fix the parser please second block"},
		{"bbbb2222", "hello world", "hello world"},
	}
	for _, c := range cases {
		s := got[c.id]
		assert.Equal(t, c.first, s.FirstPrompt, "id %s", c.id)
		assert.Equal(t, c.last, s.LastPrompt, "id %s", c.id)
	}
}

func TestSessionsMissingRoot(t *testing.T) {
	list, err := New(filepath.Join(t.TempDir(), "nope")).Sessions()
	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestSessionsHugeLine(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "p")
	require.NoError(t, os.Mkdir(dir, 0o755))
	huge := `{"type":"file-history-snapshot","blob":"` + strings.Repeat("x", 5<<20) + `"}`
	user := `{"type":"user","cwd":"` + root + `","sessionId":"s1","timestamp":"2026-01-01T00:00:00Z","message":{"content":"hi"}}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "s1.jsonl"), []byte(huge+"\n"+user+"\n"), 0o600))
	list, err := New(root).Sessions()
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, session.StatusLive, list[0].Status)
	assert.Equal(t, "s1", list[0].ID)
	assert.Equal(t, "hi", list[0].FirstPrompt)
}

func TestResumeCmd(t *testing.T) {
	got := New("x").ResumeCmd(session.Session{ID: "abc"})
	assert.Equal(t, []string{"claude", "--resume", "abc"}, got)
}

func TestName(t *testing.T) {
	assert.Equal(t, "claude", New("x").Name())
}

func TestDefaultRoot(t *testing.T) {
	t.Setenv("HOME", "/home/test")
	got, err := DefaultRoot()
	require.NoError(t, err)
	assert.Equal(t, "/home/test/.claude/projects", got)
}
