package core

import "math/rand/v2"

// EndlessRun is a drill that deals a random card from the deck each time,
// forever: repeats are allowed, but the identical card is never dealt twice
// consecutively unless the deck holds only one card. There is no self-grade
// and no progress; Advance simply deals the next card. Like DeckRun, an
// EndlessRun is ephemeral: abandoning one loses nothing.
//
// A run whose Answer setting is type has the user type the keys of a card
// dealt description side first, wherever they can be typed, and shows how the
// answer came out. It still grades nothing.
type EndlessRun struct {
	typedAnswering
	deck        Deck
	firstSide   FirstSide
	rng         *rand.Rand
	index       int
	currentSide Side
	flipped     bool
}

// NewEndlessRun starts an Endless Mode drill over deck, drawing cards with
// the given random source, presenting each dealt card's first side per
// firstSide and taking its answer per answer. The source is injectable so
// tests can seed it deterministically. deck must be non-empty.
func NewEndlessRun(deck Deck, src rand.Source, firstSide FirstSide, answer Answer) *EndlessRun {
	r := &EndlessRun{
		typedAnswering: typedAnswering{setting: answer},
		deck:           deck, firstSide: firstSide, rng: rand.New(src), index: -1,
	}
	r.deal()
	return r
}

// deal draws the next card to present, avoiding the card just dealt unless
// the deck holds only one card, and resolves its first side.
func (r *EndlessRun) deal() {
	next := r.index
	for next == r.index && len(r.deck) > 1 {
		next = r.rng.IntN(len(r.deck))
	}
	if len(r.deck) == 1 {
		next = 0
	}
	r.index = next
	r.currentSide = r.firstSide.resolve(r.rng)
	r.flipped = false
	r.show(r.Current(), r.currentSide)
}

// InTerminal tells the run what the terminal can report of a key press. A
// run starts out in a classic terminal; a card whose answer has not begun is
// decided afresh, so it is typed wherever the terminal lets it be.
func (r *EndlessRun) InTerminal(terminal Terminal) { r.inTerminal(terminal, r.flipped) }

// Current returns the card currently being drilled.
func (r *EndlessRun) Current() Card { return r.deck[r.index] }

// CurrentSide reports which side the current card was dealt on: the side
// shown before Flip() is called.
func (r *EndlessRun) CurrentSide() Side { return r.currentSide }

// VisibleSide reports the side actually on display right now, accounting
// for whether the card has been flipped. A Typed answer that has reached its
// outcome shows the keys side.
func (r *EndlessRun) VisibleSide() Side {
	if r.flipped || r.answer.Outcome != OutcomePending {
		return r.currentSide.other()
	}
	return r.currentSide
}

// Flipped reports whether the current card has been flipped to its other
// side.
func (r *EndlessRun) Flipped() bool { return r.flipped }

// Flip reveals the current card's other side. A card answered by typing is
// not flipped.
func (r *EndlessRun) Flip() {
	if !r.AnsweredByTyping() {
		r.flipped = true
	}
}

// TypeKey takes key, one key press in card notation, as the next key of the
// Typed answer to the current card and reports where the answer stands. Once
// it is got or missed the card shows its keys side until Advance.
func (r *EndlessRun) TypeKey(key string) Outcome {
	return r.typeKey(key)
}

// Advance deals the next random card, never the identical card just shown
// unless the deck holds only one card. There is no grading: Endless Mode has
// no notion of got-it or missed-it.
func (r *EndlessRun) Advance() { r.deal() }

// SelfGrades reports whether the user Self-grades the cards that are
// flipped: Endless Mode has no grading.
func (r *EndlessRun) SelfGrades() bool { return false }
