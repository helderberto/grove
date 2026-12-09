package ui

import (
	"errors"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/helderberto/grove/internal/git"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
			assert.Equal(t, c.want, d.confirm != nil, "confirm %+v", d.confirm)
		})
	}
}

func TestDashRemoveCancel(t *testing.T) {
	for _, k := range []tea.Msg{typed("n"), typed("N"), tea.KeyMsg{Type: tea.KeyEsc}} {
		f := &fakeGit{}
		d, cmd := pressDash(f.dash(), typed("j"), typed("d"), k)
		assert.Nil(t, d.confirm, "%v", k)
		assert.Nil(t, cmd, "%v", k)
		assert.False(t, d.quitting, "%v", k)
	}
}

func TestDashRemoveIgnoresOtherKeys(t *testing.T) {
	f := &fakeGit{}
	d, cmd := pressDash(f.dash(), typed("j"), typed("d"), typed("q"), typed("j"))
	assert.NotNil(t, d.confirm)
	assert.Nil(t, cmd)
	assert.Equal(t, 1, d.tree)
}

func TestDashRemoveYes(t *testing.T) {
	f := &fakeGit{}
	d, cmd := pressDash(f.dash(), typed("j"), typed("d"), typed("y"))
	require.NotNil(t, cmd, "want deferred remove cmd")
	require.Empty(t, f.removed)
	d = run(d, cmd)
	assert.Equal(t, []string{"/w/grove/.claude/worktrees/feat"}, f.removed)
	assert.Nil(t, d.confirm)
	require.Len(t, d.trees, 2)
	assert.Equal(t, "empty", d.trees[1].Repo)
	assert.Equal(t, 1, d.tree)
}

func TestDashRemoveError(t *testing.T) {
	f := &fakeGit{err: errors.New("contains modified or untracked files")}
	d, cmd := pressDash(f.dash(), typed("j"), typed("d"), typed("y"))
	d = run(d, cmd)
	require.NotNil(t, d.confirm)
	require.Error(t, d.confirm.err)
	require.Len(t, d.trees, 3)
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	d.theme.Gone = "#123456"
	gone := termenv.TrueColor.Color(string(d.theme.Gone)).Sequence(false)
	out := d.View()
	lines := strings.Split(out, "\n")
	i := slices.IndexFunc(lines, func(line string) bool { return strings.Contains(line, "untracked") })
	require.NotEqual(t, -1, i, out)
	before, _, _ := strings.Cut(lines[i], "untracked")
	assert.Contains(t, before, gone, "error line not in gone color")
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
			assert.Contains(t, out, want)
		}
	}
}
