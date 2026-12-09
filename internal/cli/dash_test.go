package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/git"
	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type dashHarness struct {
	*harness
	trees  []git.Tree
	opts   PickOptions
	result DashResult
	err    error
}

func newDashHarness(agents ...fakeAgent) *dashHarness {
	d := &dashHarness{harness: newHarness(agents...)}
	d.env.Worktrees = func(context.Context, string) ([]git.Worktree, error) {
		return nil, errors.New("not a git repository")
	}
	d.env.Dash = func(trees []git.Tree, opts PickOptions) (DashResult, error) {
		d.trees, d.opts = trees, opts
		return d.result, d.err
	}
	return d
}

func treeIDs(trees []git.Tree) []string {
	var ids []string
	for _, t := range trees {
		for _, s := range t.Sessions {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

func TestDashTrees(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"dash"}, "id-live"},
		{[]string{"dash", "--all"}, "id-live id-gone"},
		{[]string{"--all", "dash"}, "id-live id-gone"},
	}
	for _, c := range cases {
		h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{gone, live}})
		require.Equal(t, 0, Run(t.Context(), c.args, h.env), "%v: %s", c.args, h.errOut.String())
		assert.Equal(t, c.want, strings.Join(treeIDs(h.trees), " "), "%v", c.args)
	}
}

func TestDashResumesChosen(t *testing.T) {
	h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	h.result.Session = &live
	require.Equal(t, 0, Run(t.Context(), []string{"dash"}, h.env), h.errOut.String())
	assert.Equal(t, "/w/grove claude --resume id-live", strings.Join(h.resumed, " "))
	assert.False(t, h.picked.ran, "picker should not run")
}

func TestDashSearchOpensPicker(t *testing.T) {
	h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{gone, live}})
	h.result.Search = true
	h.pick = &live
	require.Equal(t, 0, Run(t.Context(), []string{"dash"}, h.env), h.errOut.String())
	assert.True(t, h.picked.ran)
	assert.Len(t, h.picked.list, 2)
	assert.Equal(t, "/w/grove claude --resume id-live", strings.Join(h.resumed, " "))
}

func TestDashQuitDoesNotResume(t *testing.T) {
	h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	assert.Equal(t, 0, Run(t.Context(), []string{"dash"}, h.env))
	assert.Nil(t, h.resumed)
	assert.False(t, h.picked.ran)
}

func TestDashError(t *testing.T) {
	h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	h.err = errors.New("tty")
	assert.Equal(t, 1, Run(t.Context(), []string{"dash"}, h.env))
	assert.Contains(t, h.errOut.String(), "tty")
}

func TestDashIcons(t *testing.T) {
	h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	require.Equal(t, 0, Run(t.Context(), []string{"dash", "--icons"}, h.env), h.errOut.String())
	assert.True(t, h.opts.Icons, "icons should pass through")
}
