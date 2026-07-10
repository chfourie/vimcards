package core

import "math/rand/v2"

// DeckRun is a drill through a shuffled deck where each card appears exactly
// once and the run ends when the deck is exhausted. Each card presents its
// description side first; Flip reveals the keys side; Advance moves to the
// next card. Runs are ephemeral: abandoning one loses nothing.
type DeckRun struct {
	order   []Card
	pos     int
	flipped bool
}

// NewDeckRun starts a Deck Run over deck, shuffled with the given random
// source. The source is injectable so tests can seed it deterministically.
func NewDeckRun(deck Deck, src rand.Source) *DeckRun {
	order := make([]Card, len(deck))
	copy(order, deck)
	rand.New(src).Shuffle(len(order), func(i, j int) {
		order[i], order[j] = order[j], order[i]
	})
	return &DeckRun{order: order}
}

// Current returns the card being drilled, or ok=false when the run is done.
func (r *DeckRun) Current() (card Card, ok bool) {
	if r.Done() {
		return Card{}, false
	}
	return r.order[r.pos], true
}

// Flipped reports whether the current card shows its keys side.
func (r *DeckRun) Flipped() bool { return r.flipped }

// Flip reveals the keys side of the current card.
func (r *DeckRun) Flip() { r.flipped = true }

// Advance moves to the next card, presented on its description side.
func (r *DeckRun) Advance() {
	if r.Done() {
		return
	}
	r.pos++
	r.flipped = false
}

// Done reports whether every card in the run has been dealt.
func (r *DeckRun) Done() bool { return r.pos >= len(r.order) }

// Progress returns the 1-based position of the current card and the total
// number of cards in the run.
func (r *DeckRun) Progress() (pos, total int) {
	pos = r.pos + 1
	if pos > len(r.order) {
		pos = len(r.order)
	}
	return pos, len(r.order)
}
