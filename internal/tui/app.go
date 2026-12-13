package tui

import (
	tea "charm.land/bubbletea/v2"
)

// Screen is one screen of the TUI: the setup menu, a drill, the Reference
// and so on. Update returns the Screen to show next, which is how one screen
// hands over to another.
type Screen interface {
	Update(tea.Msg) (Screen, tea.Cmd)
	View() string
}

// app is the Bubble Tea program around the Screens: it shows the current one
// on the terminal's alternate screen and keeps what the session learns about
// the terminal.
type app struct {
	screen Screen

	// kittyKeyboard is whether the terminal reports keys through the kitty
	// keyboard protocol. It stays false until the terminal says so, which a
	// terminal without the protocol never does.
	kittyKeyboard bool
}

// Run shows first in the terminal and returns when the user quits.
func Run(first Screen) error {
	_, err := tea.NewProgram(newApp(first)).Run()
	return err
}

func newApp(first Screen) app { return app{screen: first} }

func (a app) Init() tea.Cmd { return tea.RequestBackgroundColor }

func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		darkBackground = msg.IsDark()
	case tea.KeyboardEnhancementsMsg:
		a.kittyKeyboard = msg.SupportsKeyDisambiguation()
	}
	var cmd tea.Cmd
	a.screen, cmd = a.screen.Update(msg)
	return a, cmd
}

func (a app) View() tea.View {
	view := tea.NewView(a.screen.View())
	view.AltScreen = true
	return view
}
