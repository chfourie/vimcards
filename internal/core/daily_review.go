package core

import "math/rand/v2"

// DefaultRation is how many New cards one pull of the next Ration introduces
// unless told otherwise.
const DefaultRation = 15

// DailyReview is the session for learning across days: it deals every Due
// card, then New cards only when the user pulls the next Ration, always
// description side first, self-graded like a Deck Run. Each grade updates the
// Progress it was started with.
//
// A review whose Answer setting is type grades a card from the keys the user
// types instead, wherever the card's keys can be typed.
type DailyReview struct {
	typedAnswering
	queue    []Card
	isNew    map[Identity]bool
	answered map[Identity]bool
	requeued int
	progress Progress
	today    Date
	deck     Deck
	ration   int
	rng      *rand.Rand
}

// NewDailyReview starts today's review of the whole deck: every Due card,
// shuffled with src, and no New cards, taking each card's answer per answer.
// It works on its own copy of progress.
func NewDailyReview(deck Deck, progress Progress, today Date, ration int, answer Answer, src rand.Source) *DailyReview {
	r := &DailyReview{
		typedAnswering: typedAnswering{setting: answer},
		isNew:          map[Identity]bool{},
		answered:       map[Identity]bool{},
		progress:       progress.clone(),
		today:          today,
		deck:           deck,
		ration:         ration,
		rng:            rand.New(src),
	}

	r.queue = dueCards(deck, r.progress, today)
	r.rng.Shuffle(len(r.queue), func(i, j int) {
		r.queue[i], r.queue[j] = r.queue[j], r.queue[i]
	})
	r.deal()
	return r
}

func (r *DailyReview) deal() {
	if r.Done() {
		r.showNothing()
		return
	}
	r.show(r.queue[0], SideDescription)
}

// PullNextRation adds one Ration's worth of New cards to a finished review,
// in introduction order. They count as introduced today once graded.
func (r *DailyReview) PullNextRation() {
	if !r.Done() {
		return
	}
	for _, card := range r.nextRation() {
		r.isNew[card.Identity()] = true
		r.queue = append(r.queue, card)
	}
	r.deal()
}

func (r *DailyReview) nextRation() []Card {
	return newCardsToIntroduce(r.deck, r.progress, r.ration)
}

// NextRationSize is how many New cards the next pull would introduce: the
// Ration, or fewer when fewer New cards are left in the Deck.
func (r *DailyReview) NextRationSize() int { return len(r.nextRation()) }

func dueCards(deck Deck, progress Progress, today Date) []Card {
	var due []Card
	for _, card := range deck {
		if p, reviewed := progress[card.Identity()]; reviewed && p.isDue(today) {
			due = append(due, card)
		}
	}
	return due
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

func (r *DailyReview) VisibleSide() Side { return r.visible(SideDescription) }

// TypeKey takes key as the next key of the Typed answer to the current card.
// Once the answer is got or missed it has updated Progress the way the
// matching self-grade does, there and then, so nothing is lost should the
// user quit before moving on.
func (r *DailyReview) TypeKey(key string) Outcome {
	outcome := r.typedAnswering.TypeKey(key)
	if gotIt, ok := r.decided(); ok {
		r.recordFirstAnswerOfTheDay(r.queue[0].Identity(), gotIt)
	}
	return outcome
}

// Next moves on from a Typed answer that has reached its outcome, re-queuing
// the card after a miss. A card that is flipped waits for its self-grade
// instead.
func (r *DailyReview) Next() {
	if gotIt, ok := r.decided(); ok {
		r.retireOrRequeue(gotIt)
	}
}

// Grade self-grades the flipped card, reporting whether it took effect: it
// does nothing before the card is flipped or once the review is done.
func (r *DailyReview) Grade(gotIt bool) (tookEffect bool) {
	if r.Done() || !r.flipped {
		return false
	}
	r.recordFirstAnswerOfTheDay(r.queue[0].Identity(), gotIt)
	r.retireOrRequeue(gotIt)
	return true
}

func (r *DailyReview) retireOrRequeue(gotIt bool) {
	card := r.queue[0]
	r.queue = r.queue[1:]
	if !gotIt {
		r.queue = append(r.queue, card)
		r.requeued++
	}
	r.deal()
}

func (r *DailyReview) recordFirstAnswerOfTheDay(id Identity, gotIt bool) {
	if r.answered[id] {
		return
	}
	r.answered[id] = true
	before, reviewed := r.progress[id]
	r.progress[id] = graded(before, reviewed, gotIt, r.today)
}

func (r *DailyReview) SelfGrades() bool { return true }

func (r *DailyReview) Done() bool { return len(r.queue) == 0 }

// Remaining counts the cards still to be got, re-queued ones included.
func (r *DailyReview) Remaining() int { return len(r.queue) }

// Requeued counts how many times a card has been missed and re-queued.
func (r *DailyReview) Requeued() int { return r.requeued }

func (r *DailyReview) Progress() Progress { return r.progress.clone() }

// TodaysKeys lists the cards of the session's Deck introduced today, as of
// the latest grade.
func (r *DailyReview) TodaysKeys() Deck { return TodaysKeys(r.deck, r.progress, r.today) }

// TodaysCards lists the cards of the session's Deck answered today, as of the
// latest grade: the Due cards reviewed and the New cards introduced.
func (r *DailyReview) TodaysCards() Deck { return TodaysCards(r.deck, r.progress, r.today) }

// DueCardsReviewedToday counts today's cards that were not introduced today.
func (r *DailyReview) DueCardsReviewedToday() int {
	return len(r.TodaysCards()) - len(r.TodaysKeys())
}

// PracticeTodaysCards starts a practice round over today's cards: a Deck Run,
// description side first, shuffled with the review's random source. It is
// ephemeral like any Deck Run, so its grades never touch Progress. Its cards
// are answered per the review's Answer setting, in the review's terminal.
func (r *DailyReview) PracticeTodaysCards() *DeckRun {
	run := NewDeckRun(r.TodaysCards(), r.rng, FirstSideDescription, r.setting)
	run.InTerminal(r.terminal)
	return run
}

// CaughtUp reports a finished review with no New cards left in the Deck to
// pull: there is nothing to do until NextDue.
func (r *DailyReview) CaughtUp() bool {
	return r.Done() && r.NextRationSize() == 0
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
