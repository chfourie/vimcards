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

// typedAnswering is the part of a drill that takes the answer to the card on
// show, typed or flipped. A drill embeds it with its Answer setting, calls
// show for every card it deals, and applies the outcome of a Typed answer
// the way it applies the matching Self-grade.
type typedAnswering struct {
	setting  Answer
	terminal Terminal
	// shown is the card on show, nil once the drill has none left.
	shown   *showing
	matcher *matcher
	answer  TypedAnswer
	flipped bool
}

// showing is a card as it was dealt.
type showing struct {
	card Card
	side Side
}

// show starts the answer to a card dealt on side, by typing or by flipping
// as the Answer setting and the terminal decide.
func (t *typedAnswering) show(card Card, side Side) {
	t.shown = &showing{card: card, side: side}
	t.matcher = t.setting.matcherFor(card, side, t.terminal)
	t.answer, t.flipped = TypedAnswer{}, false
}

// showNothing is for a drill that has no card left to show.
func (t *typedAnswering) showNothing() {
	t.shown, t.matcher, t.answer, t.flipped = nil, nil, TypedAnswer{}, false
}

// InTerminal tells the drill what the terminal can report of a key press. A
// drill starts out in a classic terminal, and a terminal is only known to
// have the kitty keyboard protocol once it says so, which is after the first
// card is dealt. So the card on show is decided afresh, and typed wherever
// the terminal lets it be, unless its answer has begun: flipped, or a key
// typed.
func (t *typedAnswering) InTerminal(terminal Terminal) {
	if terminal == t.terminal {
		return
	}
	t.terminal = terminal
	if t.shown != nil && !t.flipped && len(t.answer.Typed) == 0 {
		t.show(t.shown.card, t.shown.side)
	}
}

// Flipped reports whether the current card has been flipped to its other
// side.
func (t *typedAnswering) Flipped() bool { return t.flipped }

// Flip reveals the current card's other side. A card answered by typing is
// not flipped.
func (t *typedAnswering) Flip() {
	if t.shown != nil && !t.AnsweredByTyping() {
		t.flipped = true
	}
}

// FlipInstead gives up the pending Typed answer for a flip of the card: the
// keys typed so far are dropped ungraded, the card shows its other side, and
// it is Self-graded where the drill grades. It is the way out for a card
// whose keys never reach vimcards. The card is answered by typing again the
// next time it is dealt. A Typed answer that has reached its outcome stands.
func (t *typedAnswering) FlipInstead() {
	if t.answer.Outcome == OutcomePending {
		t.matcher, t.answer = nil, TypedAnswer{}
		t.Flip()
	}
}

// visible is the side on show of a card dealt on side: its other side once
// it is turned.
func (t *typedAnswering) visible(dealt Side) Side {
	if t.Turned() {
		return dealt.other()
	}
	return dealt
}

// AnsweredByTyping reports whether the current card takes a Typed answer;
// otherwise it is flipped and Self-graded.
func (t *typedAnswering) AnsweredByTyping() bool { return t.matcher != nil }

// AwaitsKeys reports whether a Typed answer to the current card is pending,
// so that every key press is answer input.
func (t *typedAnswering) AwaitsKeys() bool {
	return t.AnsweredByTyping() && t.answer.Outcome == OutcomePending
}

// ShowsOutcome reports whether the Typed answer to the current card has
// reached its outcome, which stays on show with the keys side until the
// drill moves on.
func (t *typedAnswering) ShowsOutcome() bool { return t.answer.Outcome != OutcomePending }

// TakesTypedAnswers reports whether the drill takes Typed answers at all,
// whatever the current card.
func (t *typedAnswering) TakesTypedAnswers() bool { return t.setting == AnswerType }

// TypedAnswer is the Typed answer to the current card so far. It stays
// pending, with nothing typed, on a card that is flipped.
func (t *typedAnswering) TypedAnswer() TypedAnswer {
	return TypedAnswer{Typed: slices.Clone(t.answer.Typed), Outcome: t.answer.Outcome}
}

// TypeKey takes key, one key press in card notation, as the next key of the
// Typed answer to the current card and reports where the answer stands. Once
// it is got or missed the card shows its keys side until Next. A key typed
// once the outcome is reached, or on a card that is flipped, changes nothing.
func (t *typedAnswering) TypeKey(key string) Outcome {
	if t.AwaitsKeys() {
		t.answer.Typed = append(t.answer.Typed, key)
		t.answer.Outcome = t.matcher.press(key)
	}
	return t.answer.Outcome
}

// decided reports the outcome of the Typed answer to the current card as
// the Self-grade it stands for, with ok=false while it is pending.
func (t *typedAnswering) decided() (gotIt, ok bool) {
	return t.answer.Outcome == OutcomeGotIt, t.ShowsOutcome()
}

// Turned reports whether the current card has its other side on show: it is
// flipped, or its Typed answer has reached its outcome.
func (t *typedAnswering) Turned() bool { return t.flipped || t.ShowsOutcome() }
