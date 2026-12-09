package git

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/helderberto/grove/internal/session"
)

func fakeLister(calls *[]string) Lister {
	repo := []Worktree{
		{Path: "/synthetic/app", Branch: "main"},
		{Path: "/synthetic/app/.claude/worktrees/feat", Branch: "feat"},
		{Path: "/synthetic/app-wt/idle", Branch: "idle"},
	}
	return func(_ context.Context, dir string) ([]Worktree, error) {
		*calls = append(*calls, dir)
		if contains("/synthetic/app", dir) {
			return repo, nil
		}
		return nil, errors.New("not a git repository")
	}
}

func TestTrees(t *testing.T) {
	feat := session.Session{ID: "1", Repo: "app", Cwd: "/synthetic/app/.claude/worktrees/feat"}
	root := session.Session{ID: "2", Repo: "app", Cwd: "/synthetic/app/cmd"}
	plain := session.Session{ID: "3", Repo: "notes", Branch: "dev", Cwd: "/synthetic/notes"}
	again := session.Session{ID: "4", Repo: "app", Cwd: "/synthetic/app"}
	plainAgain := session.Session{ID: "5", Repo: "notes", Cwd: "/synthetic/notes/"}
	var calls []string
	got := Trees(t.Context(), []session.Session{feat, root, plain, again, plainAgain}, fakeLister(&calls))
	want := []Tree{
		{Repo: "app", Path: "/synthetic/app", Branch: "main", Sessions: []session.Session{root, again}},
		{Repo: "app", Name: "feat", Path: "/synthetic/app/.claude/worktrees/feat", Branch: "feat", Sessions: []session.Session{feat}},
		{Repo: "app", Name: "idle", Path: "/synthetic/app-wt/idle", Branch: "idle"},
		{Repo: "notes", Path: "/synthetic/notes", Branch: "dev", Sessions: []session.Session{plain, plainAgain}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	if want := []string{"/synthetic/app/.claude/worktrees/feat", "/synthetic/notes"}; !reflect.DeepEqual(calls, want) {
		t.Errorf("calls %v", calls)
	}
}

func TestTreesEmpty(t *testing.T) {
	var calls []string
	if got := Trees(t.Context(), nil, fakeLister(&calls)); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestTreeLabel(t *testing.T) {
	cases := []struct {
		tree Tree
		want string
	}{
		{Tree{Repo: "app"}, "app"},
		{Tree{Repo: "app", Name: "feat"}, "app/feat"},
	}
	for _, c := range cases {
		if got := c.tree.Label(); got != c.want {
			t.Errorf("got %q want %q", got, c.want)
		}
	}
}
