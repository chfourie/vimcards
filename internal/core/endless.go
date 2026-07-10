package core

import "math/rand/v2"

// EndlessRun is a drill that deals a random card from the deck each time,
// forever: repeats are allowed, but the identical card is never dealt twice
// consecutively unless the deck holds only one card. There is no self-grade
// and no progress; Advance simply deals the next card. Like DeckRun, an
// EndlessRun is ephemeral: abandoning one loses nothing.
type EndlessRun struct {
	deck        Deck
	firstSide   FirstSide
	rng         *rand.Rand
	index       int
	currentSide Side
	flipped     bool
}

// NewEndlessRun starts an Endless Mode drill over deck, drawing cards with
// the given random source and presenting each dealt card's first side per
// firstSide. The source is injectable so tests can seed it deterministically.
// deck must be non-empty.
func NewEndlessRun(deck Deck, src rand.Source, firstSide FirstSide) *EndlessRun {
	r := &EndlessRun{deck: deck, firstSide: firstSide, rng: rand.New(src), index: -1}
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
}

// Current returns the card currently being drilled.
func (r *EndlessRun) Current() Card { return r.deck[r.index] }

// CurrentSide reports which side the current card was dealt on: the side
// shown before Flip() is called.
func (r *EndlessRun) CurrentSide() Side { return r.currentSide }

// VisibleSide reports the side actually on display right now, accounting
// for whether the card has been flipped.
func (r *EndlessRun) VisibleSide() Side {
	if r.flipped {
		return r.currentSide.other()
	}
	return r.currentSide
}

// Flipped reports whether the current card has been flipped to its other
// side.
func (r *EndlessRun) Flipped() bool { return r.flipped }

// Flip reveals the current card's other side.
func (r *EndlessRun) Flip() { r.flipped = true }

// Advance deals the next random card, never the identical card just shown
// unless the deck holds only one card. There is no grading: Endless Mode has
// no notion of got-it or missed-it.
func (r *EndlessRun) Advance() { r.deal() }
