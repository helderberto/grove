package ui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Resume         key.Binding
	Up             key.Binding
	Down           key.Binding
	ToggleGone     key.Binding
	ToggleGroup    key.Binding
	ToggleFavorite key.Binding
	ScrollDown     key.Binding
	ScrollUp       key.Binding
	Quit           key.Binding
	Help           key.Binding
	Settings       key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Resume:         key.NewBinding(key.WithKeys("enter"), key.WithHelp("⏎", "resume")),
		Up:             key.NewBinding(key.WithKeys("up", "ctrl+p"), key.WithHelp("↑", "up")),
		Down:           key.NewBinding(key.WithKeys("down", "ctrl+n"), key.WithHelp("↓", "down")),
		ToggleFavorite: key.NewBinding(key.WithKeys("ctrl+f"), key.WithHelp("ctrl+f", "favorite")),
		ToggleGone:     key.NewBinding(key.WithKeys("ctrl+a"), key.WithHelp("ctrl+a", "show gone")),
		ToggleGroup:    key.NewBinding(key.WithKeys("ctrl+g"), key.WithHelp("ctrl+g", "group")),
		ScrollDown:     key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "preview down")),
		ScrollUp:       key.NewBinding(key.WithKeys("ctrl+u"), key.WithHelp("ctrl+u", "preview up")),
		Quit:           key.NewBinding(key.WithKeys("ctrl+c", "esc"), key.WithHelp("esc", "quit")),
		Help:           key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Settings:       key.NewBinding(key.WithKeys(","), key.WithHelp(",", "settings")),
	}
}

type vimKeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Top    key.Binding
	Bottom key.Binding
	Filter key.Binding
	Quit   key.Binding
	Normal key.Binding
}

func newVimKeyMap() vimKeyMap {
	return vimKeyMap{
		Up:     key.NewBinding(key.WithKeys("k", "up", "ctrl+p"), key.WithHelp("k", "up")),
		Down:   key.NewBinding(key.WithKeys("j", "down", "ctrl+n"), key.WithHelp("j", "down")),
		Top:    key.NewBinding(key.WithKeys("g"), key.WithHelp("gg", "top")),
		Bottom: key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "bottom")),
		Filter: key.NewBinding(key.WithKeys("/", "i"), key.WithHelp("/", "filter")),
		Quit:   key.NewBinding(key.WithKeys("q", "esc", "ctrl+c"), key.WithHelp("q", "quit")),
		Normal: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "normal")),
	}
}
