package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/helderberto/grove/internal/git"
	"github.com/muesli/termenv"
)

type fakeGit struct {
	removed []string
	err     error
	dirty   bool
}

func (f *fakeGit) dash() Dash {
	d := newDash()
	d.remove = func(t git.Tree) error {
		f.removed = append(f.removed, t.Path)
		return f.err
	}
	d.dirty = func(string) bool { return f.dirty }
	return d
}

func run(d Dash, cmd tea.Cmd) Dash {
	if cmd == nil {
		return d
	}
	next, _ := d.Update(cmd())
	return next.(Dash)
}

func TestDashRemoveOpensPopup(t *testing.T) {
	cases := []struct {
		name string
		keys []tea.Msg
		want bool
	}{
		{"claude worktree", []tea.Msg{typed("j"), typed("d")}, true},
		{"main worktree", []tea.Msg{typed("d")}, false},
		{"plain tree", []tea.Msg{typed("j"), typed("j"), typed("d")}, false},
		{"sessions panel", []tea.Msg{typed("j"), typed("2"), typed("d")}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeGit{}
			d, _ := pressDash(f.dash(), c.keys...)
			if (d.confirm != nil) != c.want {
				t.Errorf("confirm %+v", d.confirm)
			}
		})
	}
}

func TestDashRemoveCancel(t *testing.T) {
	for _, k := range []tea.Msg{typed("n"), typed("N"), tea.KeyMsg{Type: tea.KeyEsc}} {
		f := &fakeGit{}
		d, cmd := pressDash(f.dash(), typed("j"), typed("d"), k)
		if d.confirm != nil || cmd != nil || d.quitting {
			t.Errorf("%v: confirm %+v", k, d.confirm)
		}
	}
}

func TestDashRemoveIgnoresOtherKeys(t *testing.T) {
	f := &fakeGit{}
	d, cmd := pressDash(f.dash(), typed("j"), typed("d"), typed("q"), typed("j"))
	if d.confirm == nil || cmd != nil || d.tree != 1 {
		t.Errorf("confirm %+v tree %d", d.confirm, d.tree)
	}
}

func TestDashRemoveYes(t *testing.T) {
	f := &fakeGit{}
	d, cmd := pressDash(f.dash(), typed("j"), typed("d"), typed("y"))
	if cmd == nil || len(f.removed) != 0 {
		t.Fatalf("want deferred remove cmd, removed %v", f.removed)
	}
	d = run(d, cmd)
	if want := "/w/grove/.claude/worktrees/feat"; len(f.removed) != 1 || f.removed[0] != want {
		t.Errorf("removed %v", f.removed)
	}
	if d.confirm != nil || len(d.trees) != 2 || d.trees[1].Repo != "empty" || d.tree != 1 {
		t.Errorf("confirm %+v trees %+v tree %d", d.confirm, d.trees, d.tree)
	}
}

func TestDashRemoveError(t *testing.T) {
	f := &fakeGit{err: errors.New("contains modified or untracked files")}
	d, cmd := pressDash(f.dash(), typed("j"), typed("d"), typed("y"))
	d = run(d, cmd)
	if d.confirm == nil || d.confirm.err == nil || len(d.trees) != 3 {
		t.Fatalf("confirm %+v trees %d", d.confirm, len(d.trees))
	}
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	d.theme.Gone = "#123456"
	gone := termenv.TrueColor.Color(string(d.theme.Gone)).Sequence(false)
	out := d.View()
	before, _, ok := strings.Cut(out, "untracked")
	if !ok || !strings.Contains(before, gone) {
		t.Errorf("error not in gone color:\n%s", out)
	}
}

func TestDashRemovePopupView(t *testing.T) {
	cases := []struct {
		dirty bool
		want  string
	}{
		{false, "clean"},
		{true, "uncommitted changes"},
	}
	for _, c := range cases {
		f := &fakeGit{dirty: c.dirty}
		d, _ := pressDash(f.dash(), typed("j"), typed("d"))
		out := d.View()
		for _, want := range []string{"Remove worktree feat? (y/N)", "branch feat", c.want} {
			if !strings.Contains(out, want) {
				t.Errorf("view missing %q:\n%s", want, out)
			}
		}
	}
}
