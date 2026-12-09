package grok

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
	var ids []string
	for _, s := range list {
		ids = append(ids, s.ID)
	}
	require.Equal(t, []string{"g-normal", "g-title", "g-flat", "g-unhidden"}, ids)

	n := list[0]
	want := session.Session{
		Agent: "grok", ID: "g-normal", Cwd: "/synthetic/repo-one", Branch: "feat-grok",
		LastActive:  time.Date(2026, 3, 1, 10, 30, 0, 5e8, time.UTC),
		FirstPrompt: "add a grok adapter", Repo: "repo-one", Status: session.StatusGone,
	}
	assert.WithinDuration(t, want.LastActive, n.LastActive, 0)
	n.LastActive = want.LastActive
	assert.Equal(t, want, n)

	assert.Equal(t, "Fallback title", list[1].FirstPrompt, "title fallback")
	assert.WithinDuration(t, time.Date(2026, 2, 1, 11, 0, 0, 0, time.UTC), list[1].LastActive, 0, "updated_at fallback")
	assert.Equal(t, "flat shape", list[2].FirstPrompt, "flat prompt")
}

func TestSessionsMissingRoot(t *testing.T) {
	list, err := New(filepath.Join(t.TempDir(), "nope")).Sessions()
	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestResumeCmd(t *testing.T) {
	got := New("x").ResumeCmd(session.Session{ID: "abc"})
	assert.Equal(t, []string{"grok", "--resume", "abc"}, got)
}

func TestName(t *testing.T) {
	assert.Equal(t, "grok", New("x").Name())
}

func TestDefaultRoot(t *testing.T) {
	t.Setenv("GROK_HOME", "/synthetic/grok-home")
	got, err := DefaultRoot()
	require.NoError(t, err)
	assert.Equal(t, "/synthetic/grok-home", got)
	t.Setenv("GROK_HOME", "")
	t.Setenv("HOME", "/synthetic/home")
	got, err = DefaultRoot()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/synthetic/home", ".grok"), got)
}
