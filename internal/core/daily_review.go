package core

import "math/rand/v2"

// DefaultRation is how many New cards a Daily Review introduces per calendar
// day unless told otherwise.
const DefaultRation = 15

// DailyReview is the session for learning across days: it deals every Due
// card, then the day's New cards, always description side first, self-graded
// like a Deck Run. Each grade updates the Progress it was started with.
type DailyReview struct {
	queue    []Card
	isNew    map[Identity]bool
	answered map[Identity]bool
	flipped  bool
	requeued int
	progress Progress
	today    Date
	deck     Deck
	ration   int
}

// NewDailyReview starts today's review of the whole deck: every Due card,
// shuffled with src, then what is left of today's ration of New cards. It
// works on its own copy of progress.
func NewDailyReview(deck Deck, progress Progress, today Date, ration int, src rand.Source) *DailyReview {
	r := &DailyReview{
		isNew:    map[Identity]bool{},
		answered: map[Identity]bool{},
		progress: progress.clone(),
		today:    today,
		deck:     deck,
		ration:   ration,
	}

	r.queue = dueCards(deck, r.progress, today)
	rand.New(src).Shuffle(len(r.queue), func(i, j int) {
		r.queue[i], r.queue[j] = r.queue[j], r.queue[i]
	})

	r.dealNewCards(max(0, ration-r.progress.introducedOn(today)))
	return r
}

// PullNextRation adds one more Ration's worth of New cards to a finished
// review, in introduction order. They count as introduced today once graded.
func (r *DailyReview) PullNextRation() {
	if r.Done() {
		r.dealNewCards(r.ration)
	}
}

func (r *DailyReview) dealNewCards(n int) {
	newCards := newCardsInIntroductionOrder(r.deck, r.progress)
	for _, card := range newCards[:min(n, len(newCards))] {
		r.isNew[card.Identity()] = true
		r.queue = append(r.queue, card)
	}
}

func dueCards(deck Deck, progress Progress, today Date) []Card {
	var due []Card
	for _, card := range deck {
		if p, reviewed := progress[card.Identity()]; reviewed && p.isDue(today) {
			due = append(due, card)
		}
	}
	return due
}

// newCardsInIntroductionOrder lists every New card of deck in the order the
// Daily Review introduces them: Deck order.
func newCardsInIntroductionOrder(deck Deck, progress Progress) []Card {
	var newCards []Card
	for _, card := range deck {
		if _, reviewed := progress[card.Identity()]; !reviewed {
			newCards = append(newCards, card)
		}
	}
	return newCards
}

func (r *DailyReview) Current() (card Card, ok bool) {
	if r.Done() {
		return Card{}, false
	}
	return r.queue[0], true
}

func (r *DailyReview) CurrentIsNew() bool {
	card, ok := r.Current()
	return ok && r.isNew[card.Identity()]
}

func (r *DailyReview) VisibleSide() Side {
	if r.flipped {
		return SideKeys
	}
	return SideDescription
}

func (r *DailyReview) Flipped() bool { return r.flipped }

func (r *DailyReview) Flip() {
	if !r.Done() {
		r.flipped = true
	}
}

func (r *DailyReview) Grade(gotIt bool) {
	if r.Done() || !r.flipped {
		return
	}
	card := r.queue[0]
	r.queue = r.queue[1:]
	r.flipped = false
	if !gotIt {
		r.queue = append(r.queue, card)
		r.requeued++
	}
	r.recordFirstAnswerOfTheDay(card.Identity(), gotIt)
}

func (r *DailyReview) recordFirstAnswerOfTheDay(id Identity, gotIt bool) {
	if r.answered[id] {
		return
	}
	r.answered[id] = true
	before, reviewed := r.progress[id]
	r.progress[id] = graded(before, reviewed, gotIt, r.today)
}

func (r *DailyReview) Done() bool { return len(r.queue) == 0 }

// Remaining counts the cards still to be got, re-queued ones included.
func (r *DailyReview) Remaining() int { return len(r.queue) }

// Requeued counts how many times a card has been missed and re-queued.
func (r *DailyReview) Requeued() int { return r.requeued }

func (r *DailyReview) Progress() Progress { return r.progress.clone() }

// TodaysKeys lists the cards of the session's Deck introduced today, as of
// the latest grade.
func (r *DailyReview) TodaysKeys() Deck { return TodaysKeys(r.deck, r.progress, r.today) }

// CaughtUp reports a finished review with no New cards left in the Deck to
// pull: there is nothing to do until NextDue.
func (r *DailyReview) CaughtUp() bool {
	return r.Done() && len(newCardsInIntroductionOrder(r.deck, r.progress)) == 0
}

// NextDue is the earliest Due date among the Deck's reviewed cards; ok is
// false when no card of the Deck has been reviewed.
func (r *DailyReview) NextDue() (next Date, ok bool) {
	for _, card := range r.deck {
		p, reviewed := r.progress[card.Identity()]
		if reviewed && (!ok || p.Due.Before(next)) {
			next, ok = p.Due, true
		}
	}
	return next, ok
}
