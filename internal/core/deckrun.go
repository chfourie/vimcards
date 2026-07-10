package core

import "math/rand/v2"

// DeckRun is a drill through a shuffled deck where each card appears once
// and the user self-grades it after flipping: got-it retires the card,
// missed-it re-queues it at the end of the run. The run ends only once every
// card has been got once. Runs are ephemeral: abandoning one loses nothing.
type DeckRun struct {
	queue       []Card
	firstSide   FirstSide
	rng         *rand.Rand
	currentSide Side
	flipped     bool
	total       int
	gotten      int
	requeued    int
}

// NewDeckRun starts a Deck Run over deck, shuffled with the given random
// source, presenting each card's first side per firstSide. The source is
// injectable so tests can seed it deterministically; it also drives the
// per-card side draw when firstSide is random.
func NewDeckRun(deck Deck, src rand.Source, firstSide FirstSide) *DeckRun {
	queue := make([]Card, len(deck))
	copy(queue, deck)
	rng := rand.New(src)
	rng.Shuffle(len(queue), func(i, j int) {
		queue[i], queue[j] = queue[j], queue[i]
	})
	r := &DeckRun{queue: queue, firstSide: firstSide, rng: rng, total: len(queue)}
	if len(queue) > 0 {
		r.currentSide = r.resolveSide()
	}
	return r
}

// resolveSide decides the side to present for whichever card is now at the
// front of the queue. For "random" it draws independently every time it is
// called, so a re-queued card is not stuck on the side it showed before.
func (r *DeckRun) resolveSide() Side {
	switch r.firstSide {
	case FirstSideKeys:
		return SideKeys
	case FirstSideRandom:
		if r.rng.IntN(2) == 0 {
			return SideDescription
		}
		return SideKeys
	default:
		return SideDescription
	}
}

// Current returns the card being drilled, or ok=false when the run is done.
func (r *DeckRun) Current() (card Card, ok bool) {
	if r.Done() {
		return Card{}, false
	}
	return r.queue[0], true
}

// CurrentSide reports which side the current card was dealt on: the side
// shown before Flip() is called.
func (r *DeckRun) CurrentSide() Side { return r.currentSide }

// VisibleSide reports the side actually on display right now, accounting
// for whether the card has been flipped.
func (r *DeckRun) VisibleSide() Side {
	if r.flipped {
		return r.currentSide.other()
	}
	return r.currentSide
}

// Flipped reports whether the current card has been flipped to its other
// side.
func (r *DeckRun) Flipped() bool { return r.flipped }

// Flip reveals the current card's other side.
func (r *DeckRun) Flip() {
	if r.Done() {
		return
	}
	r.flipped = true
}

// Grade records the user's self-grade for the current card and advances the
// run: gotIt retires the card for good; a miss re-queues it at the end of
// the run, to be presented again. Grading is inert before the card has been
// flipped, or once the run is done.
func (r *DeckRun) Grade(gotIt bool) {
	if r.Done() || !r.flipped {
		return
	}
	card := r.queue[0]
	r.queue = r.queue[1:]
	if gotIt {
		r.gotten++
	} else {
		r.queue = append(r.queue, card)
		r.requeued++
	}
	r.flipped = false
	if !r.Done() {
		r.currentSide = r.resolveSide()
	}
}

// Done reports whether every card in the run has been got once.
func (r *DeckRun) Done() bool { return len(r.queue) == 0 }

// Progress returns the number of cards got so far (1-based, capped at
// total, so it reads as "card N of total" even on the last card) and the
// total number of distinct cards in the run.
func (r *DeckRun) Progress() (pos, total int) {
	pos = r.gotten + 1
	if pos > r.total {
		pos = r.total
	}
	return pos, r.total
}

// Remaining returns the number of cards left to get, including cards
// re-queued after a miss.
func (r *DeckRun) Remaining() int { return len(r.queue) }

// Requeued returns the number of times a card has been missed and re-queued
// so far in this run.
func (r *DeckRun) Requeued() int { return r.requeued }
