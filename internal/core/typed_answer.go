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
// embeds it with its Answer setting, calls show for every card it deals, and
// applies the Outcome typeKey reports the way it applies the matching
// Self-grade.
type typedAnswering struct {
	setting  Answer
	terminal Terminal
	// shown is the card on show while how it is answered is still open to
	// be decided afresh.
	shown   *showing
	matcher *matcher
	answer  TypedAnswer
}

// showing is a card as it was dealt.
type showing struct {
	card Card
	side Side
}

// show starts the answer to a card dealt on side, by typing or by flipping
// as the Answer setting and the terminal decide.
func (t *typedAnswering) show(card Card, side Side) {
	t.showNothing()
	t.shown = &showing{card: card, side: side}
	t.matcher, _ = t.setting.matcherFor(card, side, t.terminal)
}

// showNothing ends the answer to the last card of a drill that has no card
// left to show.
func (t *typedAnswering) showNothing() {
	t.shown, t.matcher, t.answer = nil, nil, TypedAnswer{}
}

// inTerminal takes terminal as the terminal the drill's keys arrive from. A
// terminal is only known to have the kitty keyboard protocol once it says
// so, which is after the first card is dealt, so the card on show is decided
// afresh unless its answer has begun: flipped, a key typed, or switched to
// flipping.
func (t *typedAnswering) inTerminal(terminal Terminal, flipped bool) {
	if terminal == t.terminal {
		return
	}
	t.terminal = terminal
	if t.shown != nil && !flipped && len(t.answer.Typed) == 0 {
		t.show(t.shown.card, t.shown.side)
	}
}

// AnsweredByTyping reports whether the current card takes a Typed answer;
// otherwise it is flipped and Self-graded.
func (t *typedAnswering) AnsweredByTyping() bool { return t.matcher != nil }

// TakesTypedAnswers reports whether the drill takes Typed answers at all,
// whatever the current card.
func (t *typedAnswering) TakesTypedAnswers() bool { return t.setting == AnswerType }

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
