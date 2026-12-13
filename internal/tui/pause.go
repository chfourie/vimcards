package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// pauseScreen is where <C-c> leads while a Typed answer is pending: the one
// place the usual controls can be reached from the typing screen, where
// every other key is answer input. Nothing here grades the card.
type pauseScreen struct {
	paused   pausableScreen
	drill    pausableDrill
	showHelp bool
}

// pausableScreen is a drill screen whose typing screen can be paused.
type pausableScreen interface {
	Screen
	// leave backs out of the drill, as the screen's own esc does wherever
	// esc is a control.
	leave() (Screen, tea.Cmd)
	// helpOverlay is the screen's `?` help.
	helpOverlay() string
	// windowSize is the size the screen draws itself at, zero when unknown.
	windowSize() (width, height int)
}

// pausableDrill is a drill whose pending Typed answer can be given up for a
// flip of the card. Every core drill that takes Typed answers is one.
type pausableDrill interface {
	typedDrill
	AnswerByFlipping()
	Flip()
	SelfGrades() bool
}

func (p pauseScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return p.passOn(msg)
	}
	if p.showHelp {
		switch controlKey(press) {
		case "ctrl+c":
			return p, tea.Quit
		case "?", "esc", "q", "space", "enter":
			p.showHelp = false
		}
		return p, nil
	}
	switch controlKey(press) {
	case "enter":
		return p.paused, nil
	case "f":
		p.drill.AnswerByFlipping()
		p.drill.Flip()
		return p.paused, nil
	case "esc":
		return p.paused.leave()
	case "q", "ctrl+c":
		return p, tea.Quit
	case "?":
		p.showHelp = true
	}
	return p, nil
}

// passOn hands the paused screen a message that is not a key press, a
// resize above all, so it is up to date when the user resumes or leaves.
func (p pauseScreen) passOn(msg tea.Msg) (Screen, tea.Cmd) {
	next, cmd := p.paused.Update(msg)
	if still, ok := next.(pausableScreen); ok {
		p.paused = still
	}
	return p, cmd
}

// pauseBindings are the pause screen's keys, worded for a drill that
// Self-grades the card it flips or for one that grades nothing.
func pauseBindings(selfGrades bool) []binding {
	flip := "flip this card"
	if selfGrades {
		flip += " and grade it yourself"
	}
	return []binding{
		{"enter", "resume this card, the keys typed so far kept"},
		{"f", flip},
		{"?", "help"},
		{"esc", "leave the drill"},
		{"q", "quit vimcards"},
	}
}

func pauseView(selfGrades bool) string {
	title := titleStyle.Render("paused")
	if selfGrades {
		title += dimStyle.Render("  ·  this card is not graded")
	}
	rows := append([]string{title, ""}, bindingRows(pauseBindings(selfGrades))...)
	return helpBoxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, rows...))
}

func (p pauseScreen) View() string {
	view := pauseView(p.drill.SelfGrades())
	if p.showHelp {
		view = p.paused.helpOverlay()
	}
	width, height := p.paused.windowSize()
	if width == 0 || height == 0 {
		return view
	}
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, view)
}
