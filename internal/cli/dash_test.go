package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/git"
	"github.com/helderberto/grove/internal/session"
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
		if code := Run(t.Context(), c.args, h.env); code != 0 {
			t.Fatalf("%v: code %d: %s", c.args, code, h.errOut.String())
		}
		if got := strings.Join(treeIDs(h.trees), " "); got != c.want {
			t.Errorf("%v: got %q want %q", c.args, got, c.want)
		}
	}
}

func TestDashResumesChosen(t *testing.T) {
	h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	h.result.Session = &live
	if code := Run(t.Context(), []string{"dash"}, h.env); code != 0 {
		t.Fatalf("code %d: %s", code, h.errOut.String())
	}
	if want := "/w/grove claude --resume id-live"; strings.Join(h.resumed, " ") != want {
		t.Errorf("resumed %v", h.resumed)
	}
	if h.picked.ran {
		t.Error("picker should not run")
	}
}

func TestDashSearchOpensPicker(t *testing.T) {
	h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{gone, live}})
	h.result.Search = true
	h.pick = &live
	if code := Run(t.Context(), []string{"dash"}, h.env); code != 0 {
		t.Fatalf("code %d: %s", code, h.errOut.String())
	}
	if !h.picked.ran || len(h.picked.list) != 2 {
		t.Errorf("picker ran %v with %d", h.picked.ran, len(h.picked.list))
	}
	if want := "/w/grove claude --resume id-live"; strings.Join(h.resumed, " ") != want {
		t.Errorf("resumed %v", h.resumed)
	}
}

func TestDashQuitDoesNotResume(t *testing.T) {
	h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	if code := Run(t.Context(), []string{"dash"}, h.env); code != 0 || h.resumed != nil || h.picked.ran {
		t.Errorf("code %d resumed %v", code, h.resumed)
	}
}

func TestDashError(t *testing.T) {
	h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	h.err = errors.New("tty")
	if code := Run(t.Context(), []string{"dash"}, h.env); code != 1 || !strings.Contains(h.errOut.String(), "tty") {
		t.Errorf("code %d err %q", code, h.errOut.String())
	}
}

func TestDashIcons(t *testing.T) {
	h := newDashHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	Run(t.Context(), []string{"dash", "--icons"}, h.env)
	if !h.opts.Icons {
		t.Error("icons should pass through")
	}
}
