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
	showHelp bool
}

// pausableScreen is a drill's Screen, whose typing screen can be paused.
type pausableScreen interface {
	Screen
	// leave backs out of the drill, as the screen's own esc does wherever
	// esc is a control.
	leave() (Screen, tea.Cmd)
	// helpOverlay is the screen's `?` help.
	helpOverlay() string
	shared() drillScreen
}

func (p pauseScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return p.passOn(msg)
	}
	key := controlKey(press)
	if p.showHelp {
		return p, helpKey(&p.showHelp, key)
	}
	switch key {
	case "enter":
		return p.paused, nil
	case "f":
		p.paused.shared().drill.FlipInstead()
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
	shared := p.paused.shared()
	if p.showHelp {
		return shared.centred(p.paused.helpOverlay())
	}
	return shared.centred(pauseView(shared.drill.SelfGrades()))
}
