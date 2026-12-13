package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/chfourie/vimcards/internal/core"
)

// drill is a core drill as its Screen drives it. The drills differ in what
// they deal and in whether they grade, not in how a card is answered.
type drill interface {
	InTerminal(core.Terminal)
	TakesTypedAnswers() bool
	SelfGrades() bool

	AwaitsKeys() bool
	TypeKey(key string) core.Outcome
	TypedAnswer() core.TypedAnswer
	ShowsOutcome() bool
	FlipInstead()

	Flip()
	Flipped() bool
	Turned() bool
	VisibleSide() core.Side
	Next()
}

// drillScreen is what the Screen of every drill keeps and does alike. Each
// of them embeds it, so a change to how a card is answered on screen is made
// here once.
type drillScreen struct {
	drill         drill
	showHelp      bool
	width, height int
}

// drillControl is what a message asks of a drill's Screen that drillScreen
// cannot do for it.
type drillControl int

const (
	noControl drillControl = iota
	quitControl
	leaveControl
	pauseControl
	gotItControl
	missedItControl
	// typedControl says a key of the Typed answer was taken, for a Screen
	// with something to do once the answer is got or missed.
	typedControl
)

// shared is the drillScreen embedded in a drill's Screen.
func (d drillScreen) shared() drillScreen { return d }

// endKey reports the control key pressed on the screen a drill that is done
// ends on, whose keys are the Screen's own. The help overlay, where it is
// up, still takes the key.
func (d drillScreen) endKey(msg tea.Msg, done bool) (key string, pressed bool) {
	press, isKey := msg.(tea.KeyPressMsg)
	if !isKey || !done || d.showHelp {
		return "", false
	}
	return controlKey(press), true
}

// control takes msg as every drill's Screen does: a resize, what the
// terminal turned out to report, and the keys of the help overlay, of a
// Typed answer and of a card that is flipped. It reports what is left for
// the Screen itself to do.
func (d *drillScreen) control(msg tea.Msg) drillControl {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		d.width, d.height = msg.Width, msg.Height
	case heardTerminal:
		d.drill.InTerminal(msg.reports)
	case tea.KeyPressMsg:
		return d.keyControl(msg)
	}
	return noControl
}

func (d *drillScreen) keyControl(msg tea.KeyPressMsg) drillControl {
	if d.showHelp {
		if helpKey(&d.showHelp, controlKey(msg)) != nil {
			return quitControl
		}
		return noControl
	}
	if d.drill.AwaitsKeys() {
		return d.typingScreenKey(msg)
	}
	switch controlKey(msg) {
	case "q", "ctrl+c":
		return quitControl
	case "esc":
		return leaveControl
	case "?":
		d.showHelp = true
	case "space", "enter":
		if d.drill.Turned() {
			d.drill.Next()
		} else {
			d.drill.Flip()
		}
	case "y":
		return gotItControl
	case "n":
		return missedItControl
	}
	return noControl
}

// typingScreenKey handles a key press on the typing screen: the pause key
// pauses, and every other key is the next key of the Typed answer.
func (d drillScreen) typingScreenKey(msg tea.KeyPressMsg) drillControl {
	switch key, ok := keyNotation(msg); {
	case key == core.PauseKey:
		return pauseControl
	case ok:
		d.drill.TypeKey(key)
		return typedControl
	}
	return noControl
}

// follow does what control asks of screen wherever every drill's Screen
// does the same.
func follow(screen pausableScreen, control drillControl) (Screen, tea.Cmd) {
	switch control {
	case quitControl:
		return screen, tea.Quit
	case leaveControl:
		return screen.leave()
	case pauseControl:
		return pauseScreen{paused: screen}, nil
	}
	return screen, nil
}

// cardFace renders the face and the key hints of card, the drill's current
// one: the typing screen and then the answer screen of a Typed answer, or
// either side of a card that is flipped. backTo names the screen esc leads
// to, empty when esc quits.
func (d drillScreen) cardFace(card core.Card, backTo string) (face, hint string) {
	sep := faintStyle.Render("   ·   ")
	helpAndLeave := sep + keyHint("?", "help") + sep + leaveHintTo(backTo)

	switch answer := d.drill.TypedAnswer(); {
	case d.drill.AwaitsKeys():
		return typingFace(card, answer.Typed), keyHint("ctrl+c", "pause")
	case d.drill.ShowsOutcome():
		return answerFace(card, answer), keyHint("space/enter", "next") + helpAndLeave
	}

	face = descriptionFace(card)
	if d.drill.VisibleSide() == core.SideKeys {
		face = keysFace(card)
	}
	switch {
	case !d.drill.Flipped():
		hint = keyHint("space/enter", "flip")
	case d.drill.SelfGrades():
		hint = keyHint("y", "got it") + sep + keyHint("n", "missed it")
	default:
		hint = keyHint("space/enter", "next card")
	}
	return face, hint + helpAndLeave
}

// help renders the drill's `?` overlay: the Screen's own bindings under the
// help on Typed answers, where the drill takes them, and over how to leave.
func (d drillScreen) help(title string, own []binding, backTo string) string {
	return helpView(title, withLeaveTo(withTypedAnswers(d.drill, own), backTo))
}

func (d drillScreen) centred(view string) string { return centred(view, d.width, d.height) }
