package mcp

import (
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
)

func TestSessionsForFile(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		args  map[string]any
		ids   []string
		isErr bool
	}{
		{"absolute", map[string]any{"path": "/w/grove/a.go"}, []string{"c1", "c2"}, false},
		{"relative with repo", map[string]any{"path": "b.go", "repo": "grove"}, []string{"c1"}, false},
		{"relative other repo", map[string]any{"path": "b.go", "repo": "old"}, nil, false},
		{"absolute with repo", map[string]any{"path": "/w/grove/a.go", "repo": "OLD"}, nil, false},
		{"limit", map[string]any{"path": "/w/grove/a.go", "limit": 1}, []string{"c1"}, false},
		{"relative needs repo", map[string]any{"path": "a.go"}, nil, true},
		{"path required", map[string]any{"path": ""}, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out forFileOutput
			res := call(t, standard(t), "sessions_for_file", tc.args, &out)
			assert.Equal(t, tc.isErr, res.IsError)
			var ids []string
			for _, s := range out.Sessions {
				ids = append(ids, s.ID)
			}
			assert.Equal(t, tc.ids, ids)
		})
	}
}

func TestHotspots(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		args  map[string]any
		want  []hotspot
		isErr bool
	}{
		{"ranked", map[string]any{"repo": "grove"}, []hotspot{
			{Repo: "grove", File: "a.go", Sessions: 2, LastTouched: "2026-03-01T11:00:00Z"},
			{Repo: "grove", File: "b.go", Sessions: 1, LastTouched: "2026-03-01T11:00:00Z"},
			{Repo: "grove", File: "/etc/hosts", Sessions: 1, LastTouched: "2026-02-27T12:00:00Z"},
		}, false},
		{"age window", map[string]any{"repo": "grove", "age": "1d", "limit": 1}, []hotspot{
			{Repo: "grove", File: "a.go", Sessions: 1, LastTouched: "2026-03-01T11:00:00Z"},
		}, false},
		{"bad age", map[string]any{"age": "soon"}, nil, true},
		{"bad repo", map[string]any{"repo": "a b"}, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out hotspotsOutput
			res := call(t, standard(t), "hotspots", tc.args, &out)
			assert.Equal(t, tc.isErr, res.IsError)
			if !tc.isErr {
				assert.Equal(t, tc.want, out.Files)
			}
		})
	}
}

func TestHotspotsAllRepos(t *testing.T) {
	t.Parallel()
	var out hotspotsOutput
	call(t, standard(t), "hotspots", nil, &out)
	assert.Len(t, out.Files, 5)
	assert.Equal(t, "a.go", out.Files[0].File)
}

func TestClamp(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 20, clamp(0, 20, 100))
	assert.Equal(t, 20, clamp(-3, 20, 100))
	assert.Equal(t, 5, clamp(5, 20, 100))
	assert.Equal(t, 100, clamp(500, 20, 100))
}

func TestShellQuote(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "abc", shellQuote("abc"))
	assert.Equal(t, "''", shellQuote(""))
	assert.Equal(t, `'it'\''s'`, shellQuote("it's"))
}

func TestResumeUnknownAgent(t *testing.T) {
	t.Parallel()
	s := &server{}
	assert.Empty(t, s.resumeCommand(session.Session{Agent: "none"}))
}
