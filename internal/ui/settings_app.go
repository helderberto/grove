package ui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type SettingsOptions struct {
	Theme  Theme
	Height int
	Auto   func() Theme
}

type SettingsApp struct {
	m     Model
	saved bool
}

func NewSettingsApp(cur Settings, opts SettingsOptions) SettingsApp {
	theme := opts.Theme
	for _, t := range withAuto(Themes(), opts.Auto) {
		if t.Name == cur.Theme {
			theme = t
		}
	}
	m := New(nil, Options{Auto: opts.Auto, ShowGone: cur.ShowGone, GroupByRepo: cur.GroupByRepo, Keymap: cur.Keymap, Theme: theme, Inline: true, Height: opts.Height})
	m.openSettings()
	return SettingsApp{m: m}
}

func (a SettingsApp) Result() (Settings, bool) {
	m := a.m
	return Settings{Theme: m.theme.Name, Keymap: keymapName(m.vim), ShowGone: m.showGone, GroupByRepo: m.group}, a.saved
}

func (a SettingsApp) Init() tea.Cmd { return nil }

func (a SettingsApp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		next, cmd := a.m.Update(msg)
		a.m = next.(Model)
		return a, cmd
	}
	a.m, _, _ = a.m.handleSettingsKey(k)
	switch {
	case a.m.quitting:
		return a, tea.Quit
	case !a.m.settings.open:
		a.saved = key.Matches(k, settingsKeys.Apply)
		a.m.quitting = true
		return a, tea.Quit
	}
	return a, nil
}

func (a SettingsApp) View() string {
	if a.m.quitting {
		return ""
	}
	return a.m.settingsOverlay()
}

func RunSettings(a SettingsApp) (Settings, bool, error) {
	final, err := runInline(a)
	if err != nil {
		return Settings{}, false, err
	}
	s, saved := final.(SettingsApp).Result()
	return s, saved, nil
}
