package tui

import (
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/chfourie/vimcards/internal/core"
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

	// terminal is what the terminal can report of a key press. It stays
	// classic until the terminal says it has the kitty keyboard protocol,
	// which a terminal without the protocol never does.
	terminal core.Terminal
}

// terminalScreen is a Screen that goes by what the terminal can report of a
// key press. The app tells whichever one is current, so a screen opened
// later in the session, or built before the terminal answered, knows too.
type terminalScreen interface {
	Screen
	inTerminal(core.Terminal) Screen
}

// Run shows first in the terminal and returns when the user quits. It asks
// the terminal for its background before the program starts, so the first
// frame is already drawn in the matching colours.
func Run(first Screen) error {
	darkBackground = lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
	_, err := tea.NewProgram(newApp(first)).Run()
	return err
}

func newApp(first Screen) app { return app{screen: first} }

func (a app) Init() tea.Cmd { return nil }

func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyboardEnhancementsMsg); ok {
		a.terminal = core.TerminalClassic
		if msg.SupportsKeyDisambiguation() {
			a.terminal = core.TerminalKitty
		}
	}
	var cmd tea.Cmd
	a.screen, cmd = a.screen.Update(msg)
	if screen, ok := a.screen.(terminalScreen); ok {
		a.screen = screen.inTerminal(a.terminal)
	}
	return a, cmd
}

func (a app) View() tea.View {
	view := tea.NewView(a.screen.View())
	view.AltScreen = true
	view.KeyboardEnhancements.ReportAlternateKeys = true
	return view
}
