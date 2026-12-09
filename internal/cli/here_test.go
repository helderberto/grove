package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/helderberto/grove/internal/git"
	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHereScopesToRepoWorktrees(t *testing.T) {
	list := []session.Session{
		{ID: "root", Cwd: "/w/grove"},
		{ID: "sub", Cwd: "/w/grove/internal"},
		{ID: "wt", Cwd: "/elsewhere/grove-feat"},
		{ID: "prefix", Cwd: "/w/grove-other"},
		{ID: "other", Cwd: "/w/sandwright"},
	}
	repo := func(context.Context, string) ([]git.Worktree, error) {
		return []git.Worktree{{Path: "/w/grove"}, {Path: "/elsewhere/grove-feat"}}, nil
	}
	noRepo := func(context.Context, string) ([]git.Worktree, error) { return nil, errors.New("not a git repository") }
	cases := []struct {
		name string
		cwd  string
		list git.Lister
		want []string
	}{
		{"main checkout and linked worktrees", "/w/grove", repo, []string{"root", "sub", "wt"}},
		{"outside git, sessions under cwd", "/w/grove/internal", noRepo, []string{"sub"}},
	}
	for _, c := range cases {
		var got []string
		for _, s := range here(t.Context(), list, hereEnv{cwd: c.cwd, worktrees: c.list}) {
			got = append(got, s.ID)
		}
		assert.Equal(t, c.want, got, c.name)
	}
}

func TestRunHereFlag(t *testing.T) {
	other := live
	other.ID, other.Cwd = "id-other", "/w/other"
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{live, other}})
	h.env.Getwd = func() (string, error) { return "/w/grove", nil }
	h.env.Worktrees = func(context.Context, string) ([]git.Worktree, error) { return []git.Worktree{{Path: "/w/grove"}}, nil }
	require.Equal(t, 0, Run(t.Context(), []string{"--here"}, h.env), h.errOut.String())
	require.Len(t, h.picked.list, 1)
	assert.Equal(t, "id-live", h.picked.list[0].ID)
}

func TestRunHereGetwdError(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	h.env.Getwd = func() (string, error) { return "", errors.New("cwd removed") }
	assert.Equal(t, 1, Run(t.Context(), []string{"--here"}, h.env))
	assert.False(t, h.picked.ran)
}
