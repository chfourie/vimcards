package tui

import (
	"os"
	"time"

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

	// terminal is what the terminal can report of a key press. A terminal
	// with the kitty keyboard protocol says so a moment after the first
	// screen is up; one without it says nothing at all.
	terminal core.Terminal
	// terminalKnown is whether the terminal has answered or has had its time
	// to. Until then it may yet turn out to have the protocol.
	terminalKnown bool
}

// terminalAnswerWait is how long a terminal gets to say it has the kitty
// keyboard protocol before its silence is taken to mean it lacks it.
const terminalAnswerWait = 200 * time.Millisecond

// terminalSilentMsg says terminalAnswerWait is over.
type terminalSilentMsg struct{}

// terminalScreen is a Screen that goes by what the terminal can report of a
// key press. The app tells whichever one is current once the terminal is
// known, so a screen opened later in the session, or built before the
// terminal answered, knows too.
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

func (a app) Init() tea.Cmd {
	return tea.Tick(terminalAnswerWait, func(time.Time) tea.Msg { return terminalSilentMsg{} })
}

func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyboardEnhancementsMsg:
		a.terminalKnown = true
		a.terminal = core.TerminalClassic
		if msg.SupportsKeyDisambiguation() {
			a.terminal = core.TerminalKitty
		}
	case terminalSilentMsg:
		a.terminalKnown = true
	}
	var cmd tea.Cmd
	a.screen, cmd = a.screen.Update(msg)
	if screen, ok := a.screen.(terminalScreen); ok && a.terminalKnown {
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
