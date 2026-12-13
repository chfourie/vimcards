package core

import "math/rand/v2"

// DeckRun is a drill through a shuffled deck where each card appears once
// and the user self-grades it after flipping: got-it retires the card,
// missed-it re-queues it at the end of the run. The run ends only once every
// card has been got once. Runs are ephemeral: abandoning one loses nothing.
//
// A run whose Answer setting is type grades a card dealt description side
// first from the keys the user types instead, wherever the card's keys can be
// typed.
type DeckRun struct {
	typedAnswering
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
// source, presenting each card's first side per firstSide and taking its
// answer per answer. The source is injectable so tests can seed it
// deterministically; it also drives the per-card side draw when firstSide is
// random.
func NewDeckRun(deck Deck, src rand.Source, firstSide FirstSide, answer Answer) *DeckRun {
	queue := make([]Card, len(deck))
	copy(queue, deck)
	rng := rand.New(src)
	rng.Shuffle(len(queue), func(i, j int) {
		queue[i], queue[j] = queue[j], queue[i]
	})
	r := &DeckRun{
		typedAnswering: typedAnswering{setting: answer},
		queue:          queue, firstSide: firstSide, rng: rng, total: len(queue),
	}
	r.deal()
	return r
}

// deal presents the card at the head of the queue, resolving its first side.
func (r *DeckRun) deal() {
	r.flipped = false
	if r.Done() {
		r.showNothing()
		return
	}
	r.currentSide = r.firstSide.resolve(r.rng)
	r.show(r.queue[0], r.currentSide)
}

// InTerminal tells the run what the terminal can report of a key press. A
// run starts out in a classic terminal; a card whose answer has not begun is
// decided afresh, so it is typed wherever the terminal lets it be.
func (r *DeckRun) InTerminal(terminal Terminal) { r.inTerminal(terminal, r.flipped) }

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
// for whether the card has been flipped. A Typed answer that has reached its
// outcome shows the keys side.
func (r *DeckRun) VisibleSide() Side {
	if r.flipped || r.answer.Outcome != OutcomePending {
		return r.currentSide.other()
	}
	return r.currentSide
}

// Flipped reports whether the current card has been flipped to its other
// side.
func (r *DeckRun) Flipped() bool { return r.flipped }

// Flip reveals the current card's other side. A card answered by typing is
// not flipped.
func (r *DeckRun) Flip() {
	if r.Done() || r.AnsweredByTyping() {
		return
	}
	r.flipped = true
}

// TypeKey takes key, one key press in card notation, as the next key of the
// Typed answer to the current card and reports where the answer stands. Once
// it is got or missed the card shows its keys side until Next.
func (r *DeckRun) TypeKey(key string) Outcome {
	return r.typeKey(key)
}

// Next moves on from a Typed answer that has reached its outcome, applying
// it as the matching self-grade.
func (r *DeckRun) Next() {
	switch r.answer.Outcome {
	case OutcomeGotIt:
		r.retireOrRequeue(true)
	case OutcomeMissedIt:
		r.retireOrRequeue(false)
	}
}

// Grade records the user's self-grade for the current card and advances the
// run: gotIt retires the card for good; a miss re-queues it at the end of
// the run, to be presented again. Grading is inert before the card has been
// flipped, or once the run is done.
func (r *DeckRun) Grade(gotIt bool) {
	if r.Done() || !r.flipped {
		return
	}
	r.retireOrRequeue(gotIt)
}

func (r *DeckRun) retireOrRequeue(gotIt bool) {
	card := r.queue[0]
	r.queue = r.queue[1:]
	if gotIt {
		r.gotten++
	} else {
		r.queue = append(r.queue, card)
		r.requeued++
	}
	r.deal()
}

// SelfGrades reports whether the user Self-grades the cards that are
// flipped: a Deck Run does.
func (r *DeckRun) SelfGrades() bool { return true }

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
