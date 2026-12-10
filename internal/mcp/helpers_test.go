package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/helderberto/grove/internal/agent"
	"github.com/helderberto/grove/internal/session"
)

type fakeAgent struct {
	name string
	list []session.Session
	err  error
}

func (f fakeAgent) Name() string                         { return f.name }
func (f fakeAgent) Sessions() ([]session.Session, error) { return f.list, f.err }
func (f fakeAgent) ResumeCmd(s session.Session) []string { return []string{f.name, "--resume", s.ID} }

type fakeReader struct {
	fakeAgent
	text string
	err  error
}

func (f fakeReader) Transcript(context.Context, session.Session) (string, error) {
	return f.text, f.err
}

var _ agent.Transcriber = fakeReader{}

var now = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func secret() string { return "gh" + "p_" + strings.Repeat("a1B2", 8) }

func fixtures() []session.Session {
	return []session.Session{
		{
			Agent: "claude", ID: "c1", Repo: "grove", Worktree: "wt", Branch: "main", Cwd: "/w/grove", Status: session.StatusLive,
			LastActive: now.Add(-time.Hour), Title: "Login PR", Run: "background, done", FirstPrompt: "fix the parser token " + secret(), LastPrompt: "done",
			Files: []string{"/w/grove/a.go", "/w/grove/b.go", "/w/grove/a.go"},
		},
		{
			Agent: "claude", ID: "c2", Repo: "grove", Branch: "dev", Cwd: "/w/grove", Status: session.StatusLive,
			LastActive: now.Add(-48 * time.Hour), FirstPrompt: "refactor", Files: []string{"/w/grove/a.go", "/etc/hosts"},
		},
		{
			Agent: "claude", ID: "c3", Repo: "old", Branch: "x", Cwd: "/w/old", Status: session.StatusGone,
			LastActive: now.Add(-24 * 100 * time.Hour), FirstPrompt: "ancient", Files: []string{"/w/old/z.go"},
		},
		{
			Agent: "grok", ID: "g1", Repo: "other", Cwd: "/w/other dir", Status: session.StatusLive,
			LastActive: now.Add(-2 * time.Hour), FirstPrompt: "grok thing", Files: []string{"/w/other dir/q.go"},
		},
	}
}

func connect(t *testing.T, agents ...agent.Agent) *sdk.ClientSession {
	t.Helper()
	srv := newServer(Options{Agents: agents, Version: "test", Now: func() time.Time { return now }})
	st, ct := sdk.NewInMemoryTransports()
	_, err := srv.Connect(t.Context(), st, nil)
	require.NoError(t, err)
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test"}, nil).Connect(t.Context(), ct, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func call(t *testing.T, cs *sdk.ClientSession, tool string, args map[string]any, out any) *sdk.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(t.Context(), &sdk.CallToolParams{Name: tool, Arguments: args})
	require.NoError(t, err)
	if !res.IsError && out != nil {
		raw, err := json.Marshal(res.StructuredContent)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, out))
	}
	return res
}

func standard(t *testing.T) *sdk.ClientSession {
	t.Helper()
	text := "user: hi " + secret() + "\nassistant: " + strings.Repeat("x ", 20)
	return connect(t,
		fakeReader{name: "claude", list: fixtures()[:3], text: text},
		fakeAgent{name: "grok", list: fixtures()[3:]},
	)
}
