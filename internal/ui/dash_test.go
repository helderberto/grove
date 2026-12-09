package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/helderberto/grove/internal/git"
	"github.com/helderberto/grove/internal/session"
)

func sampleTrees() []git.Tree {
	list := sample()
	feat := session.Session{Agent: "grok", ID: "id-4", Repo: "grove", Worktree: "feat", Branch: "feat", Cwd: "/w/grove/.claude/worktrees/feat", FirstPrompt: "add dash", Status: session.StatusLive, LastActive: time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)}
	return []git.Tree{
		{Repo: "grove", Path: "/w/grove", Branch: "main", Sessions: []session.Session{list[0], list[1]}},
		{Repo: "grove", Name: "feat", Path: "/w/grove/.claude/worktrees/feat", Branch: "feat", Sessions: []session.Session{feat}},
		{Repo: "empty", Path: "/w/empty", Branch: "main"},
	}
}

func newDash() Dash {
	d := NewDash(sampleTrees(), DashOptions{Now: func() time.Time { return time.Date(2026, 1, 3, 3, 0, 0, 0, time.UTC) }})
	next, _ := d.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return next.(Dash)
}

func pressDash(d Dash, msgs ...tea.Msg) (Dash, tea.Cmd) {
	var cmd tea.Cmd
	for _, msg := range msgs {
		var next tea.Model
		next, cmd = d.Update(msg)
		d = next.(Dash)
	}
	return d, cmd
}

var (
	keyTab      = tea.KeyMsg{Type: tea.KeyTab}
	keyShiftTab = tea.KeyMsg{Type: tea.KeyShiftTab}
	keyEnter    = tea.KeyMsg{Type: tea.KeyEnter}
	keyDown     = tea.KeyMsg{Type: tea.KeyDown}
	keyUp       = tea.KeyMsg{Type: tea.KeyUp}
)

func TestDashFocus(t *testing.T) {
	cases := []struct {
		name string
		keys []tea.Msg
		want panelID
	}{
		{"starts on trees", nil, treesPanel},
		{"2 jumps to sessions", []tea.Msg{typed("2")}, sessionsPanel},
		{"1 jumps back to trees", []tea.Msg{typed("2"), typed("1")}, treesPanel},
		{"tab cycles forward", []tea.Msg{keyTab}, sessionsPanel},
		{"tab wraps", []tea.Msg{keyTab, keyTab}, treesPanel},
		{"shift-tab wraps backward", []tea.Msg{keyShiftTab}, sessionsPanel},
		{"enter on trees focuses sessions", []tea.Msg{keyEnter}, sessionsPanel},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, _ := pressDash(newDash(), c.keys...)
			if d.focus != c.want {
				t.Errorf("focus %v want %v", d.focus, c.want)
			}
		})
	}
}

func TestDashTreeSelectionFiltersSessions(t *testing.T) {
	cases := []struct {
		name string
		keys []tea.Msg
		want []string
	}{
		{"first tree", nil, []string{"id-1", "id-2"}},
		{"j selects second tree", []tea.Msg{typed("j")}, []string{"id-4"}},
		{"down selects second tree", []tea.Msg{keyDown}, []string{"id-4"}},
		{"empty tree", []tea.Msg{typed("j"), typed("j")}, nil},
		{"clamps at bottom", []tea.Msg{typed("j"), typed("j"), typed("j")}, nil},
		{"k moves back up", []tea.Msg{typed("j"), typed("k")}, []string{"id-1", "id-2"}},
		{"up clamps at top", []tea.Msg{keyUp}, []string{"id-1", "id-2"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, _ := pressDash(newDash(), c.keys...)
			var got []string
			for _, s := range d.sessions() {
				got = append(got, s.ID)
			}
			if len(got) != len(c.want) {
				t.Fatalf("got %v want %v", got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Errorf("got %v want %v", got, c.want)
				}
			}
		})
	}
}

func TestDashTreeChangeResetsSessionCursor(t *testing.T) {
	d, _ := pressDash(newDash(), typed("2"), typed("j"), typed("1"), typed("j"), typed("k"))
	if d.sess != 0 || d.tree != 0 {
		t.Errorf("tree %d sess %d", d.tree, d.sess)
	}
}

func TestDashEnterResumesSession(t *testing.T) {
	cases := []struct {
		name string
		keys []tea.Msg
		want string
	}{
		{"first session", []tea.Msg{typed("2"), keyEnter}, "id-1"},
		{"j in sessions moves", []tea.Msg{typed("2"), typed("j"), keyEnter}, "id-2"},
		{"other tree", []tea.Msg{typed("j"), keyEnter, keyEnter}, "id-4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, cmd := pressDash(newDash(), c.keys...)
			if d.Chosen() == nil || d.Chosen().ID != c.want {
				t.Fatalf("chosen %+v", d.Chosen())
			}
			if !isQuit(cmd) {
				t.Error("want quit")
			}
		})
	}
}

func TestDashEnterOnEmptyTreeDoesNothing(t *testing.T) {
	d, cmd := pressDash(newDash(), typed("j"), typed("j"), typed("2"), keyEnter)
	if d.Chosen() != nil || cmd != nil {
		t.Errorf("chosen %+v", d.Chosen())
	}
}

func TestDashSlashOpensSearch(t *testing.T) {
	d, cmd := pressDash(newDash(), typed("/"))
	if !d.Search() || d.Chosen() != nil || !isQuit(cmd) {
		t.Errorf("search %v chosen %+v", d.Search(), d.Chosen())
	}
}

func TestDashQuit(t *testing.T) {
	for _, k := range []tea.Msg{typed("q"), tea.KeyMsg{Type: tea.KeyEsc}, tea.KeyMsg{Type: tea.KeyCtrlC}} {
		d, cmd := pressDash(newDash(), k)
		if d.Chosen() != nil || d.Search() || !isQuit(cmd) {
			t.Errorf("%v: not a plain quit", k)
		}
	}
}

func TestDashNoTrees(t *testing.T) {
	d := NewDash(nil, DashOptions{})
	d, cmd := pressDash(d, tea.WindowSizeMsg{Width: 120, Height: 40}, typed("j"), typed("2"), typed("j"), keyEnter)
	if d.Chosen() != nil || cmd != nil || d.sessions() != nil {
		t.Errorf("chosen %+v", d.Chosen())
	}
}
