package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeAgent struct {
	name string
	list []session.Session
	err  error
}

func (f fakeAgent) Name() string                         { return f.name }
func (f fakeAgent) Sessions() ([]session.Session, error) { return f.list, f.err }
func (f fakeAgent) ResumeCmd(s session.Session) []string { return []string{f.name, "--resume", s.ID} }

var (
	t0   = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	live = session.Session{Agent: "claude", ID: "id-live", Repo: "grove", Worktree: "wt", Branch: "main", Cwd: "/w/grove", FirstPrompt: "hello there", Status: session.StatusLive, LastActive: t0.Add(time.Hour)}
	gone = session.Session{Agent: "claude", ID: "id-gone", Repo: "old", Branch: "dev", Cwd: "/w/old", FirstPrompt: "bye", Status: session.StatusGone, LastActive: t0}
)

type harness struct {
	out, errOut bytes.Buffer
	env         Env
	picked      struct {
		list []session.Session
		opts PickOptions
		ran  bool
	}
	environ map[string]string
	pick    *session.Session
	resumed []string
}

func newHarness(agents ...fakeAgent) *harness {
	h := &harness{}
	for _, a := range agents {
		h.env.Agents = append(h.env.Agents, a)
	}
	h.env.Stdout, h.env.Stderr, h.env.Version = &h.out, &h.errOut, "v1.2.3"
	h.env.Getenv = func(k string) string { return h.environ[k] }
	h.env.Pick = func(list []session.Session, opts PickOptions) (*session.Session, error) {
		h.picked.list, h.picked.opts, h.picked.ran = list, opts, true
		return h.pick, nil
	}
	h.env.Resume = func(cmd []string, cwd string) error {
		h.resumed = append([]string{cwd}, cmd...)
		return nil
	}
	return h
}

func TestLsHidesGoneByDefault(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{gone, live}})
	require.Equal(t, 0, Run(t.Context(), []string{"ls"}, h.env), h.errOut.String())
	lines := strings.Split(strings.TrimRight(h.out.String(), "\n"), "\n")
	require.Len(t, lines, 1)
	want := strings.Join([]string{"id-live", "claude", "live", "2026-01-01T01:00:00Z", "grove", "wt", "main", "/w/grove", "hello there", "", ""}, "\t")
	assert.Equal(t, want, lines[0])
}

func TestLsAllIncludesGoneSortedNewestFirst(t *testing.T) {
	for _, args := range [][]string{{"ls", "--all"}, {"--all", "ls"}} {
		h := newHarness(fakeAgent{name: "claude", list: []session.Session{gone}}, fakeAgent{name: "codex", list: []session.Session{live}})
		require.Equal(t, 0, Run(t.Context(), args, h.env), "%v", args)
		lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
		require.Len(t, lines, 2, "%v", args)
		assert.True(t, strings.HasPrefix(lines[0], "id-live"), "%v: %v", args, lines)
		assert.True(t, strings.HasPrefix(lines[1], "id-gone"), "%v: %v", args, lines)
	}
}

func TestLsTitleAndRun(t *testing.T) {
	titled := live
	titled.Title = "PR\t#259"
	titled.Run = "background, done"
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{titled}})
	require.Equal(t, 0, Run(t.Context(), []string{"ls"}, h.env), h.errOut.String())
	cols := strings.Split(strings.TrimRight(h.out.String(), "\n"), "\t")
	require.Len(t, cols, 11)
	assert.Equal(t, []string{"PR #259", "background, done"}, cols[9:])
}

func TestVersionAndHelp(t *testing.T) {
	h := newHarness()
	assert.Equal(t, 0, Run(t.Context(), []string{"--version"}, h.env))
	assert.Equal(t, "grove v1.2.3", strings.TrimSpace(h.out.String()))
	h = newHarness()
	assert.Equal(t, 0, Run(t.Context(), []string{"--help"}, h.env))
	assert.Contains(t, h.errOut.String()+h.out.String(), "Usage")
}

func TestUnknownCommand(t *testing.T) {
	h := newHarness()
	assert.Equal(t, 2, Run(t.Context(), []string{"nope"}, h.env))
	assert.Equal(t, 2, Run(t.Context(), []string{"--bogus"}, h.env), "flag")
}

func TestPickerResumesChosen(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{gone, live}})
	h.pick = &live
	require.Equal(t, 0, Run(t.Context(), nil, h.env), h.errOut.String())
	assert.Len(t, h.picked.list, 2)
	assert.False(t, h.picked.opts.ShowGone)
	assert.Equal(t, "/w/grove claude --resume id-live", strings.Join(h.resumed, " "))
}

func TestPickerAllFlagShowsGone(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	require.Equal(t, 0, Run(t.Context(), []string{"--all"}, h.env), h.errOut.String())
	assert.True(t, h.picked.opts.ShowGone)
}

func TestPickerIcons(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		environ map[string]string
		want    bool
	}{
		{"default", nil, nil, false},
		{"flag", []string{"--icons"}, nil, true},
		{"env", nil, map[string]string{"GROVE_ICONS": "1"}, true},
		{"env off", nil, map[string]string{"GROVE_ICONS": "0"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
			h.environ = c.environ
			require.Equal(t, 0, Run(t.Context(), c.args, h.env), h.errOut.String())
			assert.Equal(t, c.want, h.picked.opts.Icons)
		})
	}
}

func TestPickerCancelDoesNotResume(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	assert.Equal(t, 0, Run(t.Context(), nil, h.env))
	assert.Nil(t, h.resumed)
}

func TestAgentErrorReported(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", err: errors.New("boom")})
	assert.Equal(t, 1, Run(t.Context(), []string{"ls"}, h.env))
	assert.Contains(t, h.errOut.String(), "boom")
}
