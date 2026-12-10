package sandwright

import (
	"bytes"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/agent/claude"
	"github.com/helderberto/grove/internal/agent/codex"
	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func load(t *testing.T) ([]session.Session, string) {
	t.Helper()
	var logs bytes.Buffer
	list, err := New("testdata", slog.New(slog.NewTextHandler(&logs, nil))).Sessions()
	require.NoError(t, err)
	return list, logs.String()
}

func TestSessions(t *testing.T) {
	t.Parallel()
	list, _ := load(t)
	require.Len(t, list, 2, "unknown version, broken file and run without session skipped")

	a := list[0]
	assert.Equal(t, "bbbbbbbb-0000-4000-8000-000000000002", a.ID)
	assert.Equal(t, "codex", a.Agent)
	assert.Equal(t, "failed", a.Run)
	assert.Equal(t, "/synthetic/app/.sandwright/worktrees/issue-13", a.Cwd)
	assert.Equal(t, "app", a.Repo)
	assert.Equal(t, "issue-13", a.Worktree)
	assert.Equal(t, "sandwright/13-docs", a.Branch)
	assert.Equal(t, "Write the docs", a.FirstPrompt)
	assert.Equal(t, session.StatusGone, a.Status)
	assert.WithinDuration(t, time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC), a.LastActive, 0)

	b := list[1]
	assert.Equal(t, "aaaaaaaa-0000-4000-8000-000000000001", b.ID)
	assert.Equal(t, "claude", b.Agent)
	assert.Equal(t, "blocked", b.Run)
}

func TestSessionsWarnsAboutSkippedFiles(t *testing.T) {
	t.Parallel()
	_, logs := load(t)
	assert.Contains(t, logs, "future.json")
	assert.Contains(t, logs, "unknown run file version 2")
	assert.Contains(t, logs, "broken.json")
	assert.NotContains(t, logs, "nosession.json")
	assert.NotContains(t, logs, "notes.txt")
}

func TestSessionsMissingRoot(t *testing.T) {
	t.Parallel()
	list, err := New(filepath.Join(t.TempDir(), "nope"), slog.Default()).Sessions()
	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestResumeUsesRunAgentInWorktree(t *testing.T) {
	t.Parallel()
	list, _ := load(t)
	agents := map[string]interface {
		ResumeCmd(s session.Session) []string
	}{"claude": claude.New("x"), "codex": codex.New("x")}
	cases := []struct {
		id, cwd string
		cmd     []string
	}{
		{"bbbbbbbb-0000-4000-8000-000000000002", "/synthetic/app/.sandwright/worktrees/issue-13", []string{"codex", "resume", "bbbbbbbb-0000-4000-8000-000000000002"}},
		{"aaaaaaaa-0000-4000-8000-000000000001", "/synthetic/app/.sandwright/worktrees/issue-12", []string{"claude", "--resume", "aaaaaaaa-0000-4000-8000-000000000001"}},
	}
	for i, c := range cases {
		t.Run(c.id, func(t *testing.T) {
			t.Parallel()
			s := list[i]
			require.Contains(t, agents, s.Agent)
			assert.Equal(t, c.cmd, agents[s.Agent].ResumeCmd(s))
			assert.Equal(t, c.cwd, s.Cwd)
		})
	}
}

func TestDefaultRoot(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/synthetic/state")
	got, err := DefaultRoot()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/synthetic/state", "sandwright"), got)
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", "/synthetic/home")
	got, err = DefaultRoot()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/synthetic/home", ".local", "state", "sandwright"), got)
}

func TestName(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "sandwright", New("x", slog.Default()).Name())
	assert.Nil(t, New("x", slog.Default()).ResumeCmd(session.Session{}), "runs resume through their own agent")
}
