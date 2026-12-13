package core

import "fmt"

// Answer is the drill setting choosing how a card that shows its description
// side first is answered: type (a Typed answer) or flip (Self-grade). It is
// chosen once per drill and applied each time a card is presented.
type Answer string

const (
	AnswerType Answer = "type"
	AnswerFlip Answer = "flip"
)

// DefaultAnswer is how cards are answered unless the user chooses otherwise.
const DefaultAnswer = AnswerType

// ParseAnswer validates an Answer setting from user input (e.g. a persisted
// settings file), returning a descriptive error for anything outside type or
// flip.
func ParseAnswer(s string) (Answer, error) {
	switch Answer(s) {
	case AnswerType, AnswerFlip:
		return Answer(s), nil
	default:
		return "", fmt.Errorf("unknown answer %q (valid: type, flip)", s)
	}
}

// matcherFor decides how card, dealt on side in terminal, is answered: by
// typing, with the matcher returned, when the setting is type, the
// description side shows first and the card's keys can be typed in that
// terminal; by flipping otherwise. Every drill decides through it.
func (a Answer) matcherFor(card Card, side Side, terminal Terminal) (m *matcher, typed bool) {
	if a != AnswerType || side != SideDescription {
		return nil, false
	}
	return newMatcher(card, terminal)
}
