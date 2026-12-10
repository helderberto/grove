package mcp

import (
	"errors"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToolsListed(t *testing.T) {
	t.Parallel()
	cs := standard(t)
	res, err := cs.ListTools(t.Context(), nil)
	require.NoError(t, err)
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		assert.True(t, tool.Annotations.ReadOnlyHint, tool.Name)
		assert.NotEmpty(t, tool.Description)
		assert.NotNil(t, tool.InputSchema)
	}
	assert.ElementsMatch(t, []string{"search_sessions", "read_session", "sessions_for_file", "hotspots"}, names)
}

func TestSearchSessions(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		args map[string]any
		ids  []string
		tot  int
	}{
		{"default hides gone, newest first", nil, []string{"c1", "g1", "c2"}, 3},
		{"include gone", map[string]any{"include_gone": true}, []string{"c1", "g1", "c2", "c3"}, 4},
		{"agent filter", map[string]any{"query": "agent:grok"}, []string{"g1"}, 1},
		{"age filter", map[string]any{"query": "age:<1d"}, []string{"c1", "g1"}, 2},
		{"file filter", map[string]any{"query": "file:hosts"}, []string{"c2"}, 1},
		{"limit", map[string]any{"limit": 1}, []string{"c1"}, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out searchOutput
			call(t, standard(t), "search_sessions", tc.args, &out)
			var ids []string
			for _, s := range out.Sessions {
				ids = append(ids, s.ID)
			}
			assert.Equal(t, tc.ids, ids)
			assert.Equal(t, tc.tot, out.Total)
		})
	}
}

func TestSearchSummary(t *testing.T) {
	t.Parallel()
	var out searchOutput
	call(t, standard(t), "search_sessions", map[string]any{"query": "parser"}, &out)
	require.Len(t, out.Sessions, 1)
	s := out.Sessions[0]
	assert.Equal(t, "claude", s.Agent)
	assert.Equal(t, "grove", s.Repo)
	assert.Equal(t, "main", s.Branch)
	assert.Equal(t, "live", s.Status)
	assert.Equal(t, "2026-03-01T11:00:00Z", s.LastActive)
	assert.Equal(t, 3, s.FilesTouched)
	assert.Equal(t, "cd /w/grove && claude --resume c1", s.Resume)
	assert.Equal(t, "fix the parser token [redacted]", s.FirstPrompt)
	assert.Equal(t, "Login PR", s.Title)
	assert.Equal(t, "background, done", s.Run)
}

func TestSearchQuotesResumeCwd(t *testing.T) {
	t.Parallel()
	var out searchOutput
	call(t, standard(t), "search_sessions", map[string]any{"query": "agent:grok"}, &out)
	assert.Equal(t, "cd '/w/other dir' && grok --resume g1", out.Sessions[0].Resume)
}

func TestSearchAgentError(t *testing.T) {
	t.Parallel()
	cs := connect(t, fakeAgent{name: "claude", err: errors.New("boom")})
	res := call(t, cs, "search_sessions", nil, nil)
	assert.True(t, res.IsError)
}

func TestReadSession(t *testing.T) {
	t.Parallel()
	var out readOutput
	call(t, standard(t), "read_session", map[string]any{"id": "c1"}, &out)
	assert.Equal(t, "c1", out.Session.ID)
	assert.Contains(t, out.Transcript, "user: hi [redacted]")
	assert.NotContains(t, out.Transcript, secret())
	assert.Nil(t, out.NextOffset)
	assert.Empty(t, out.Note)
	assert.Equal(t, []string{"/w/grove/a.go", "/w/grove/b.go", "/w/grove/a.go"}, out.Files)
}

func TestReadSessionPaging(t *testing.T) {
	t.Parallel()
	cs := standard(t)
	var first, second readOutput
	call(t, cs, "read_session", map[string]any{"id": "c1", "max_chars": 10}, &first)
	require.NotNil(t, first.NextOffset)
	assert.Equal(t, 10, *first.NextOffset)
	assert.Len(t, []rune(first.Transcript), 10)
	call(t, cs, "read_session", map[string]any{"id": "c1", "max_chars": 10000, "offset": *first.NextOffset}, &second)
	assert.Nil(t, second.NextOffset)
	var whole readOutput
	call(t, cs, "read_session", map[string]any{"id": "c1"}, &whole)
	assert.Equal(t, whole.Transcript, first.Transcript+second.Transcript)
	assert.Equal(t, whole.TotalChars, second.TotalChars)
}

func TestReadSessionOffsetPastEnd(t *testing.T) {
	t.Parallel()
	var out readOutput
	call(t, standard(t), "read_session", map[string]any{"id": "c1", "offset": 100000}, &out)
	assert.Empty(t, out.Transcript)
	assert.Nil(t, out.NextOffset)
}

func TestReadSessionNoReader(t *testing.T) {
	t.Parallel()
	var out readOutput
	call(t, standard(t), "read_session", map[string]any{"id": "g1"}, &out)
	assert.Equal(t, "g1", out.Session.ID)
	assert.Empty(t, out.Transcript)
	assert.Contains(t, out.Note, "no transcript reader")
}

func TestReadSessionErrors(t *testing.T) {
	t.Parallel()
	failing := connect(t, fakeReader{name: "claude", list: fixtures()[:1], err: errors.New("gone")})
	cases := []struct {
		name string
		cs   *sdk.ClientSession
		args map[string]any
	}{
		{"unknown id", standard(t), map[string]any{"id": "nope"}},
		{"negative offset", standard(t), map[string]any{"id": "c1", "offset": -1}},
		{"reader fails", failing, map[string]any{"id": "c1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.True(t, call(t, tc.cs, "read_session", tc.args, nil).IsError)
		})
	}
}
