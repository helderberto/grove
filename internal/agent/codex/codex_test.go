package codex

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const normalID = "11111111-1111-4111-8111-111111111111"

func TestSessions(t *testing.T) {
	list, err := New("testdata").Sessions()
	require.NoError(t, err)
	require.Len(t, list, 1, "only the interactive session with a prompt")
	s := list[0]
	want := session.Session{
		Agent:       "codex",
		ID:          normalID,
		Cwd:         "/synthetic/repo-one",
		Branch:      "feat-x",
		LastActive:  time.Date(2026, 1, 2, 10, 5, 0, 0, time.UTC),
		FirstPrompt: "fix the parser please",
		Repo:        "repo-one",
		Status:      session.StatusGone,
		Text:        "fix the parser please second prompt ignored ok",
	}
	assert.WithinDuration(t, want.LastActive, s.LastActive, 0)
	s.LastActive = want.LastActive
	assert.Equal(t, want, s)
}

func TestSessionsMissingRoot(t *testing.T) {
	list, err := New(filepath.Join(t.TempDir(), "nope")).Sessions()
	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestSessionsMtimeFallback(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sessions", "2026", "01", "01")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, "rollout-x-s1.jsonl")
	body := `{"type":"session_meta","payload":{"id":"s1","cwd":"` + root + `","source":"cli"}}` + "\n" +
		`{"type":"event_msg","payload":{"type":"user_message","message":"hi"}}` + "\n"
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	mtime := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	require.NoError(t, os.Chtimes(path, mtime, mtime))
	list, err := New(root).Sessions()
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.WithinDuration(t, mtime, list[0].LastActive, 0)
	assert.Equal(t, session.StatusLive, list[0].Status)
}

func TestResumeCmd(t *testing.T) {
	got := New("x").ResumeCmd(session.Session{ID: normalID})
	assert.Equal(t, []string{"codex", "resume", normalID}, got)
}

func TestName(t *testing.T) {
	assert.Equal(t, "codex", New("x").Name())
}

func TestRootFrom(t *testing.T) {
	existing := t.TempDir()
	cases := []struct {
		env, home, want string
	}{
		{existing, "/h", existing},
		{"", "/h", "/h/.codex"},
		{filepath.Join(existing, "missing"), "/h", "/h/.codex"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, rootFrom(c.env, c.home), "case %+v", c)
	}
}

func TestDefaultRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", "")
	got, err := DefaultRoot()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(home, ".codex"), got)
}
