package ui

import (
	"reflect"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/helderberto/grove/internal/session"
)

var ctrlG = tea.KeyMsg{Type: tea.KeyCtrlG}

func groupSample() []session.Session {
	at := func(day int) time.Time { return time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC) }
	return []session.Session{
		{ID: "a1", Repo: "alpha", Branch: "main", Status: session.StatusLive, LastActive: at(9)},
		{ID: "b1", Repo: "beta", Branch: "main", Status: session.StatusLive, LastActive: at(8)},
		{ID: "a2", Repo: "alpha", Worktree: "feat", Branch: "feat", Status: session.StatusLive, LastActive: at(7)},
		{ID: "c1", Repo: "gamma", Branch: "main", Status: session.StatusLive, LastActive: at(6)},
		{ID: "b2", Repo: "beta", Branch: "dev", Status: session.StatusLive, LastActive: at(5)},
	}
}

func groupModel(opts Options) Model {
	opts.GroupByRepo = true
	m := New(groupSample(), opts)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return next.(Model)
}

func layoutOf(m Model) []string {
	var out []string
	for _, it := range m.items {
		if it.Header {
			out = append(out, "#"+it.Group)
			continue
		}
		out = append(out, it.Session.ID)
	}
	return out
}

func TestGroupLayout(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		msgs []tea.Msg
		want []string
	}{
		{"by latest session", Options{}, nil, []string{"#alpha", "a1", "a2", "#beta", "b1", "b2", "#gamma", "c1"}},
		{"favorites first inside group", Options{Favorites: []string{"b2", "c1"}}, nil, []string{"#alpha", "a1", "a2", "#beta", "b2", "b1", "#gamma", "c1"}},
		{"filter drops empty groups", Options{}, []tea.Msg{typed("dev")}, []string{"#beta", "b2"}},
		{"ungrouped by toggle", Options{}, []tea.Msg{ctrlG}, []string{"a1", "b1", "a2", "c1", "b2"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, _ := press(groupModel(c.opts), c.msgs...)
			if got := layoutOf(m); !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %v want %v", got, c.want)
			}
		})
	}
}

func TestGroupHeaderCounts(t *testing.T) {
	m := groupModel(Options{})
	want := map[string]int{"alpha": 2, "beta": 2, "gamma": 1}
	for _, it := range m.items {
		if it.Header && it.Count != want[it.Group] {
			t.Errorf("%s count %d", it.Group, it.Count)
		}
	}
}

func TestCtrlGToggles(t *testing.T) {
	for _, keymap := range []string{"", "vim"} {
		m := New(groupSample(), Options{Keymap: keymap})
		next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		m, _ = press(next.(Model), ctrlG)
		if !m.group || len(m.items) != 8 {
			t.Errorf("%q on: group %v items %d", keymap, m.group, len(m.items))
		}
		m, _ = press(m, ctrlG)
		if m.group || len(m.items) != 5 {
			t.Errorf("%q off: group %v items %d", keymap, m.group, len(m.items))
		}
	}
}

func TestToggleGroupKeepsSelection(t *testing.T) {
	m, _ := press(groupModel(Options{}), down, down)
	if m.items[m.cursor].Session.ID != "b1" {
		t.Fatalf("on %s", m.items[m.cursor].Session.ID)
	}
	m, _ = press(m, ctrlG)
	if m.items[m.cursor].Session.ID != "b1" {
		t.Errorf("after toggle %s", m.items[m.cursor].Session.ID)
	}
}

func TestCursorSkipsHeaders(t *testing.T) {
	cases := []struct {
		name   string
		keymap string
		msgs   []tea.Msg
		want   string
	}{
		{"starts on first session", "", nil, "a1"},
		{"down crosses header", "", []tea.Msg{down, down}, "b1"},
		{"ctrl+n crosses header", "", []tea.Msg{tea.KeyMsg{Type: tea.KeyCtrlN}, tea.KeyMsg{Type: tea.KeyCtrlN}}, "b1"},
		{"up crosses header", "", []tea.Msg{down, down, up, up}, "a1"},
		{"up stops at first session", "", []tea.Msg{up, up}, "a1"},
		{"down stops at last session", "", []tea.Msg{down, down, down, down, down, down, down, down, down}, "c1"},
		{"j crosses header", "vim", []tea.Msg{typed("j"), typed("j")}, "b1"},
		{"k crosses header", "vim", []tea.Msg{typed("j"), typed("j"), typed("k"), typed("k")}, "a1"},
		{"G lands on last session", "vim", []tea.Msg{typed("G")}, "c1"},
		{"gg lands on first session", "vim", []tea.Msg{typed("G"), typed("g"), typed("g")}, "a1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, _ := press(groupModel(Options{Keymap: c.keymap}), c.msgs...)
			if it := m.items[m.cursor]; it.Header || it.Session.ID != c.want {
				t.Errorf("on %+v want %s", it, c.want)
			}
		})
	}
}

func TestEnterNeverResumesHeader(t *testing.T) {
	m := groupModel(Options{})
	m.cursor = 0
	m, cmd := press(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.Chosen() != nil || isQuit(cmd) {
		t.Errorf("chosen %v", m.Chosen())
	}
	m, _ = press(groupModel(Options{}), tea.KeyMsg{Type: tea.KeyEnter})
	if c := m.Chosen(); c == nil || c.ID != "a1" {
		t.Errorf("chosen %v", c)
	}
}

func TestHeaderScrollsIntoView(t *testing.T) {
	m := groupModel(Options{})
	m.height = 8
	m, _ = press(m, down, down, down, down, down, up, up)
	if m.items[m.cursor].Session.ID != "b1" || m.offset > m.cursor-1 {
		t.Errorf("cursor %d offset %d", m.cursor, m.offset)
	}
}

func TestHeaderRow(t *testing.T) {
	m := groupModel(Options{})
	if row := m.renderRow(m.items[0], false, 40); !strings.Contains(row, "alpha") || !strings.Contains(row, "2") {
		t.Errorf("row %q", row)
	}
}

func TestPromptCountSkipsHeaders(t *testing.T) {
	if out := groupModel(Options{}).promptLine(60); !strings.Contains(out, "5/5") {
		t.Errorf("prompt %q", out)
	}
}

func TestGroupKeyDiscoverable(t *testing.T) {
	for _, keymap := range []string{"", "vim"} {
		m := New(groupSample(), Options{Keymap: keymap})
		if out := m.footer(300); !strings.Contains(out, "ctrl+g group") {
			t.Errorf("%q footer %q", keymap, out)
		}
		var help []string
		for _, g := range m.helpGroups() {
			for _, b := range g.bindings {
				help = append(help, b.Help().Key)
			}
		}
		if !strings.Contains(strings.Join(help, " "), "ctrl+g") {
			t.Errorf("%q help %v", keymap, help)
		}
	}
	m := groupModel(Options{})
	if out := m.footer(300); !strings.Contains(out, "ctrl+g ungroup") {
		t.Errorf("footer %q", out)
	}
}

func TestSettingsGroupField(t *testing.T) {
	var got *Settings
	save := func(s Settings) error { got = &s; return nil }
	m, cmd := press(newModel(Options{Save: save}), comma, tab, tab, tab, space, enter)
	cmd()
	if got == nil || !got.GroupByRepo || got.ShowGone {
		t.Errorf("saved %+v", got)
	}
	if !m.group || !m.items[0].Header {
		t.Errorf("group %v", m.group)
	}
	if out := m.settingsOverlay(); !strings.Contains(out, "Group by repo") {
		t.Errorf("overlay %q", out)
	}
}
