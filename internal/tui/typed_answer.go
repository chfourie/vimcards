package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/chfourie/vimcards/internal/core"
)

// typedDrill is a drill whose current card may take a Typed answer. The
// typing screen and the answer screen below draw any such drill.
type typedDrill interface {
	AnsweredByTyping() bool
	TypedAnswer() core.TypedAnswer
	TypeKey(key string) core.Outcome
}

// onTypingScreen reports whether drill is waiting for the keys of a Typed
// answer. Every key press is then answer input, not a control.
func onTypingScreen(drill typedDrill) bool {
	return drill.AnsweredByTyping() && drill.TypedAnswer().Outcome == core.OutcomePending
}

// onAnswerScreen reports whether drill is showing how a Typed answer came
// out, until the user moves on.
func onAnswerScreen(drill typedDrill) bool {
	return drill.AnsweredByTyping() && drill.TypedAnswer().Outcome != core.OutcomePending
}

// typingScreenKey handles a key press on the typing screen that screen is
// showing for drill: the pause key pauses, and every other key is the next
// key of the Typed answer.
func typingScreenKey(screen pausableScreen, drill pausableDrill, msg tea.KeyPressMsg) (Screen, tea.Cmd) {
	switch key, ok := keyNotation(msg); {
	case key == core.PauseKey:
		return pauseScreen{paused: screen, drill: drill}, nil
	case ok:
		drill.TypeKey(key)
	}
	return screen, nil
}

// typedAnswerCard renders the face and the key hints of card while drill
// takes a Typed answer to it: the typing screen, then the answer screen. It
// reports false for a card that is flipped. backTo names the screen esc
// leads to from the answer screen, empty when esc quits.
func typedAnswerCard(drill typedDrill, card core.Card, backTo string) (face, hint string, typed bool) {
	switch answer := drill.TypedAnswer(); {
	case onTypingScreen(drill):
		return typingFace(card, answer.Typed), typingHint(), true
	case onAnswerScreen(drill):
		return answerFace(card, answer), answerHint(backTo), true
	default:
		return "", "", false
	}
}

var (
	missCol = adaptiveColor{Light: "#DC2626", Dark: "#F38BA8"}

	gotItStyle    = lipgloss.NewStyle().Bold(true).Foreground(goodCol)
	missedItStyle = lipgloss.NewStyle().Bold(true).Foreground(missCol)
)

// typingFace renders the typing screen's card: the description side over
// the keys typed so far, with nothing to say how many are still to come.
func typingFace(card core.Card, typed []string) string {
	echo := faintStyle.Render("type the keys")
	if len(typed) > 0 {
		echo = keysStyle.Render(strings.Join(typed, ""))
	}
	return lipgloss.JoinVertical(lipgloss.Center,
		descriptionFace(card),
		"",
		echo,
	)
}

// answerFace renders the answer screen's card: the full keys side over how
// the Typed answer came out and what was typed.
func answerFace(card core.Card, answer core.TypedAnswer) string {
	verdict := missedItStyle.Render("✗ missed it")
	if answer.Outcome == core.OutcomeGotIt {
		verdict = gotItStyle.Render("✓ got it")
	}
	return lipgloss.JoinVertical(lipgloss.Center,
		keysFace(card),
		"",
		verdict+faintStyle.Render("   ·   ")+dimStyle.Render("you typed ")+descStyle.Render(strings.Join(answer.Typed, "")),
	)
}

func typingHint() string {
	return keyHint("ctrl+c", "pause")
}

func answerHint(backTo string) string {
	sep := faintStyle.Render("   ·   ")
	return keyHint("space/enter", "next") + sep + keyHint("?", "help") + sep + leaveHintTo(backTo)
}
