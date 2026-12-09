package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
			assert.Equal(t, c.want, layoutOf(m))
		})
	}
}

func TestGroupHeaderCounts(t *testing.T) {
	m := groupModel(Options{})
	want := map[string]int{"alpha": 2, "beta": 2, "gamma": 1}
	for _, it := range m.items {
		if it.Header {
			assert.Equal(t, want[it.Group], it.Count, it.Group)
		}
	}
}

func TestCtrlGToggles(t *testing.T) {
	for _, keymap := range []string{"", "vim"} {
		m := New(groupSample(), Options{Keymap: keymap})
		next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		m, _ = press(next.(Model), ctrlG)
		assert.True(t, m.group, "%q on", keymap)
		assert.Len(t, m.items, 8, "%q on", keymap)
		m, _ = press(m, ctrlG)
		assert.False(t, m.group, "%q off", keymap)
		assert.Len(t, m.items, 5, "%q off", keymap)
	}
}

func TestToggleGroupKeepsSelection(t *testing.T) {
	m, _ := press(groupModel(Options{}), down, down)
	require.Equal(t, "b1", m.items[m.cursor].Session.ID)
	m, _ = press(m, ctrlG)
	assert.Equal(t, "b1", m.items[m.cursor].Session.ID, "after toggle")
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
			it := m.items[m.cursor]
			assert.False(t, it.Header)
			assert.Equal(t, c.want, it.Session.ID)
		})
	}
}

func TestEnterNeverResumesHeader(t *testing.T) {
	m := groupModel(Options{})
	m.cursor = 0
	m, cmd := press(m, tea.KeyMsg{Type: tea.KeyEnter})
	assert.Nil(t, m.Chosen())
	assert.False(t, isQuit(cmd))
	m, _ = press(groupModel(Options{}), tea.KeyMsg{Type: tea.KeyEnter})
	if c := m.Chosen(); assert.NotNil(t, c) {
		assert.Equal(t, "a1", c.ID)
	}
}

func TestHeaderScrollsIntoView(t *testing.T) {
	m := groupModel(Options{})
	m.height = 8
	m, _ = press(m, down, down, down, down, down, up, up)
	assert.Equal(t, "b1", m.items[m.cursor].Session.ID)
	assert.LessOrEqual(t, m.offset, m.cursor-1)
}

func TestHeaderRow(t *testing.T) {
	m := groupModel(Options{})
	row := m.renderRow(m.items[0], false, 40)
	assert.Contains(t, row, "alpha")
	assert.Contains(t, row, "2")
}

func TestPromptCountSkipsHeaders(t *testing.T) {
	assert.Contains(t, groupModel(Options{}).promptLine(60), "5/5")
}

func TestGroupKeyDiscoverable(t *testing.T) {
	for _, keymap := range []string{"", "vim"} {
		m := New(groupSample(), Options{Keymap: keymap})
		assert.Contains(t, m.footer(300), "ctrl+g group", "%q", keymap)
		var help []string
		for _, g := range m.helpGroups() {
			for _, b := range g.bindings {
				help = append(help, b.Help().Key)
			}
		}
		assert.Contains(t, strings.Join(help, " "), "ctrl+g", "%q", keymap)
	}
	m := groupModel(Options{})
	assert.Contains(t, m.footer(300), "ctrl+g ungroup")
}

func TestSettingsGroupField(t *testing.T) {
	var got *Settings
	save := func(s Settings) error { got = &s; return nil }
	m, cmd := press(newModel(Options{Save: save}), comma, tab, tab, tab, space, enter)
	cmd()
	require.NotNil(t, got)
	assert.True(t, got.GroupByRepo)
	assert.False(t, got.ShowGone)
	assert.True(t, m.group)
	assert.True(t, m.items[0].Header)
	assert.Contains(t, m.settingsOverlay(), "Group by repo")
}
