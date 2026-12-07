package ui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Resume     key.Binding
	Up         key.Binding
	Down       key.Binding
	ToggleGone key.Binding
	ScrollDown key.Binding
	ScrollUp   key.Binding
	Quit       key.Binding
	Help       key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Resume:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("⏎", "resume")),
		Up:         key.NewBinding(key.WithKeys("up", "ctrl+p"), key.WithHelp("↑", "up")),
		Down:       key.NewBinding(key.WithKeys("down", "ctrl+n"), key.WithHelp("↓", "down")),
		ToggleGone: key.NewBinding(key.WithKeys("ctrl+a"), key.WithHelp("ctrl+a", "show gone")),
		ScrollDown: key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "preview down")),
		ScrollUp:   key.NewBinding(key.WithKeys("ctrl+u"), key.WithHelp("ctrl+u", "preview up")),
		Quit:       key.NewBinding(key.WithKeys("ctrl+c", "esc"), key.WithHelp("esc", "quit")),
		Help:       key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	}
}
