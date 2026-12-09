package ui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type Settings struct {
	Theme       string
	Keymap      string
	ShowGone    bool
	GroupByRepo bool
}

type settingsField int

const (
	themeField settingsField = iota
	keymapField
	goneField
	groupField
	fieldCount
)

type settingsState struct {
	open     bool
	field    settingsField
	theme    int
	themes   []Theme
	vim      bool
	showGone bool
	group    bool
	prev     Theme
}

type settingsSavedMsg struct{ err error }

var settingsKeys = struct {
	Apply, Cancel, Next, Prev, Up, Down, Top, Bottom, Toggle key.Binding
}{
	Apply:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("⏎", "apply")),
	Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
	Next:   key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next field")),
	Prev:   key.NewBinding(key.WithKeys("shift+tab")),
	Up:     key.NewBinding(key.WithKeys("up", "k", "ctrl+p")),
	Down:   key.NewBinding(key.WithKeys("down", "j", "ctrl+n")),
	Top:    key.NewBinding(key.WithKeys("home", "g")),
	Bottom: key.NewBinding(key.WithKeys("end", "G")),
	Toggle: key.NewBinding(key.WithKeys(" ", "left", "right", "h", "l", "up", "k", "down", "j")),
}

func (m *Model) openSettings() {
	m.settings = settingsState{open: true, vim: m.vim, showGone: m.showGone, group: m.group, prev: m.theme, themes: withAuto(Themes(), m.auto)}
	for i, t := range m.settings.themes {
		if t.Name == m.theme.Name {
			m.settings.theme = i
		}
	}
}

func (m Model) handleSettingsKey(msg tea.KeyMsg) (Model, tea.Cmd, bool) {
	k, s := settingsKeys, &m.settings
	switch {
	case msg.Type == tea.KeyCtrlC:
		m.quitting = true
		return m, tea.Quit, true
	case key.Matches(msg, k.Cancel):
		s.open = false
		m.setTheme(s.prev)
	case key.Matches(msg, k.Apply):
		return m.applySettings()
	case key.Matches(msg, k.Next):
		s.field = (s.field + 1) % fieldCount
	case key.Matches(msg, k.Prev):
		s.field = (s.field + fieldCount - 1) % fieldCount
	case s.field == themeField:
		m.moveTheme(msg)
	case key.Matches(msg, k.Toggle) && s.field == keymapField:
		s.vim = !s.vim
	case key.Matches(msg, k.Toggle) && s.field == goneField:
		s.showGone = !s.showGone
	case key.Matches(msg, k.Toggle):
		s.group = !s.group
	}
	return m, nil, true
}

func withAuto(themes []Theme, auto func() Theme) []Theme {
	if auto == nil {
		return themes
	}
	return append([]Theme{auto()}, themes...)
}

func (m *Model) moveTheme(msg tea.KeyMsg) {
	k, themes, i := settingsKeys, m.settings.themes, m.settings.theme
	switch {
	case key.Matches(msg, k.Up):
		i--
	case key.Matches(msg, k.Down):
		i++
	case key.Matches(msg, k.Top):
		i = 0
	case key.Matches(msg, k.Bottom):
		i = len(themes) - 1
	}
	m.settings.theme = min(max(i, 0), len(themes)-1)
	m.setTheme(themes[m.settings.theme])
}

func (m Model) applySettings() (Model, tea.Cmd, bool) {
	s := m.settings
	m.settings.open = false
	m.setKeymap(s.vim)
	if m.showGone != s.showGone || m.group != s.group {
		m.showGone, m.group = s.showGone, s.group
		m.refilter()
	}
	if m.save == nil {
		return m, nil, true
	}
	save, out := m.save, Settings{Theme: m.theme.Name, Keymap: keymapName(s.vim), ShowGone: s.showGone, GroupByRepo: s.group}
	return m, func() tea.Msg { return settingsSavedMsg{err: save(out)} }, true
}

func (m *Model) setTheme(t Theme) {
	m.theme = t
	m.input.PromptStyle = m.input.PromptStyle.Foreground(t.Accent)
	m.input.TextStyle = m.input.TextStyle.Foreground(t.Text)
	m.syncPreview()
}

func (m *Model) setKeymap(vim bool) {
	if vim == m.vim {
		return
	}
	m.vim, m.filtering, m.pendingG = vim, false, false
	if vim {
		m.vimKeys = newVimKeyMap()
		m.input.Blur()
		return
	}
	m.input.Focus()
}

func keymapName(vim bool) string {
	if vim {
		return "vim"
	}
	return "default"
}
