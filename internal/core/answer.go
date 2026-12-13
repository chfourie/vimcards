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

// types reports whether a card dealt on side takes a Typed answer wherever
// its keys can be typed: the setting is type and the description side shows
// first.
func (a Answer) types(side Side) bool {
	return a == AnswerType && side == SideDescription
}

// matcherFor decides how card, dealt on side in terminal, is answered: by
// typing, with the matcher returned, when types(side) and the card's keys
// can be typed in that terminal; by flipping, with none, otherwise. Every
// drill decides through it.
func (a Answer) matcherFor(card Card, side Side, terminal Terminal) *matcher {
	if !a.types(side) {
		return nil
	}
	return newMatcher(card, terminal)
}

// CardsThatFlip counts the cards of deck that fall back to flipping and
// Self-grade in terminal, in a drill with this Answer setting and First
// side: the cards that would take a Typed answer when they show their
// description side, had their keys been ones the terminal can type. Under a
// random First side that is every such card, since each flips whenever it
// comes up description side first. No card falls back where none is typed
// anyway: the Answer is flip, or every card shows its keys side first.
func CardsThatFlip(deck Deck, answer Answer, first FirstSide, terminal Terminal) int {
	if !answer.types(SideDescription) || !first.deals(SideDescription) {
		return 0
	}
	flip := 0
	for _, card := range deck {
		if answer.matcherFor(card, SideDescription, terminal) == nil {
			flip++
		}
	}
	return flip
}

// FlipWarning is how many cards of deck to warn the user will flip before
// such a drill starts in terminal: CardsThatFlip where the terminal lacks
// the kitty keyboard protocol, and none where it has it. There the only
// cards that flip are the ones no terminal can type, which says nothing
// about the terminal at hand.
func FlipWarning(deck Deck, answer Answer, first FirstSide, terminal Terminal) int {
	if terminal == TerminalKitty {
		return 0
	}
	return CardsThatFlip(deck, answer, first, terminal)
}
