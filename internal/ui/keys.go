package ui

import "charm.land/bubbles/v2/key"

type keyMap struct {
	Search     key.Binding
	Pause      key.Binding
	Next       key.Binding
	Previous   key.Binding
	Restart    key.Binding
	Back       key.Binding
	Forward    key.Binding
	VolumeUp   key.Binding
	VolumeDown key.Binding
	Mute       key.Binding
	Theme      key.Binding
	Account    key.Binding
	Quit       key.Binding
}

func defaultKeys() keyMap {
	return keyMap{
		Search:     key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		Next:       key.NewBinding(key.WithKeys("n"), key.WithHelp("n/p", "skip")),
		Previous:   key.NewBinding(key.WithKeys("p")),
		Pause:      key.NewBinding(key.WithKeys("space"), key.WithHelp("space", "pause")),
		Restart:    key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "restart")),
		Back:       key.NewBinding(key.WithKeys("left"), key.WithHelp("←/→", "seek")),
		Forward:    key.NewBinding(key.WithKeys("right")),
		VolumeUp:   key.NewBinding(key.WithKeys("+", "=", "up"), key.WithHelp("+/-", "volume")),
		VolumeDown: key.NewBinding(key.WithKeys("-", "_", "down")),
		Mute:       key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "mute")),
		Theme:      key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "theme")),
		Account:    key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "account")),
		Quit:       key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

// ShortHelp lists the most important keys first, as narrow windows cut the rest.
func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Search, k.Pause, k.Next, k.Back, k.VolumeUp, k.Quit, k.Mute, k.Restart, k.Theme, k.Account}
}

func (k keyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }
