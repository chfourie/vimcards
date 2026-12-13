package core

import "slices"

// Outcome is where a Typed answer stands: pending while the keys typed so
// far could still become the card's combination, then got it or missed it.
type Outcome int

const (
	OutcomePending Outcome = iota
	OutcomeGotIt
	OutcomeMissedIt
)

func (o Outcome) String() string {
	switch o {
	case OutcomeGotIt:
		return "got it"
	case OutcomeMissedIt:
		return "missed it"
	default:
		return "pending"
	}
}

// TypedAnswer is the user's answer to the current showing of a card: the
// keys typed so far, each in card notation as it was typed, and what they
// came to.
type TypedAnswer struct {
	Typed   []string
	Outcome Outcome
}

// typedAnswering is the part of a drill that takes Typed answers. A drill
// embeds it, calls show for every card it deals, and applies the Outcome
// typeKey reports the way it applies the matching Self-grade.
type typedAnswering struct {
	enabled bool
	matcher *matcher
	answer  TypedAnswer
}

// show starts the answer to a card dealt on side: by typing when the drill
// takes Typed answers, the description side shows first and the card's keys
// can be typed; by flipping otherwise.
func (t *typedAnswering) show(card Card, side Side) {
	t.showNothing()
	if !t.enabled || side != SideDescription {
		return
	}
	if matcher, typeable := newMatcher(card); typeable {
		t.matcher = matcher
	}
}

// showNothing ends the answer to the last card of a drill that has no card
// left to show.
func (t *typedAnswering) showNothing() {
	t.matcher, t.answer = nil, TypedAnswer{}
}

// AnsweredByTyping reports whether the current card takes a Typed answer;
// otherwise it is flipped and Self-graded.
func (t *typedAnswering) AnsweredByTyping() bool { return t.matcher != nil }

// TakesTypedAnswers reports whether the drill takes Typed answers at all,
// whatever the current card.
func (t *typedAnswering) TakesTypedAnswers() bool { return t.enabled }

// TypedAnswer is the Typed answer to the current card so far. It stays
// pending, with nothing typed, on a card that is flipped.
func (t *typedAnswering) TypedAnswer() TypedAnswer {
	return TypedAnswer{Typed: slices.Clone(t.answer.Typed), Outcome: t.answer.Outcome}
}

// typeKey takes key, one key press in card notation, as the next key of the
// Typed answer. A key typed once the outcome is reached, or on a card that
// is flipped, changes nothing.
func (t *typedAnswering) typeKey(key string) Outcome {
	if t.AnsweredByTyping() && t.answer.Outcome == OutcomePending {
		t.answer.Typed = append(t.answer.Typed, key)
		t.answer.Outcome = t.matcher.press(key)
	}
	return t.answer.Outcome
}
