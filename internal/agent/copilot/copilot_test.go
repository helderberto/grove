package copilot

import (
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
	require.Len(t, list, 2, "no prompt and malformed skipped")

	a := list[0]
	assert.Equal(t, "aaaaaaaa-0000-4000-8000-000000000001", a.ID)
	assert.Equal(t, "copilot", a.Agent)
	assert.Equal(t, "/synthetic/repo-one", a.Cwd)
	assert.Equal(t, "repo-one", a.Repo)
	assert.Equal(t, "feat-x", a.Branch)
	assert.Equal(t, session.StatusGone, a.Status)
	assert.Equal(t, "fix the parser please", a.FirstPrompt)
	assert.WithinDuration(t, time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC), a.LastActive, 0)

	b := list[1]
	assert.Equal(t, "bbbbbbbb-0000-4000-8000-000000000002", b.ID)
	assert.Equal(t, "Write release notes", b.FirstPrompt, "falls back to name")
}

func TestSessionsMissingRoot(t *testing.T) {
	list, err := New(filepath.Join(t.TempDir(), "nope")).Sessions()
	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestDefaultRoot(t *testing.T) {
	t.Setenv("COPILOT_HOME", "/synthetic/copilot")
	got, err := DefaultRoot()
	require.NoError(t, err)
	assert.Equal(t, "/synthetic/copilot", got)
	t.Setenv("COPILOT_HOME", "")
	t.Setenv("HOME", "/synthetic/home")
	got, err = DefaultRoot()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/synthetic/home", ".copilot"), got)
}

func TestResumeCmd(t *testing.T) {
	got := New("x").ResumeCmd(session.Session{ID: "abc"})
	assert.Equal(t, []string{"copilot", "--resume=abc"}, got)
}

func TestName(t *testing.T) {
	assert.Equal(t, "copilot", New("x").Name())
}
