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
	flipped  bool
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

// deal presents the card at the head of the queue, description side first.
func (r *DailyReview) deal() {
	r.flipped = false
	if r.Done() {
		r.showNothing()
		return
	}
	r.show(r.queue[0], SideDescription)
}

// InTerminal tells the review what the terminal can report of a key press. A
// review starts out in a classic terminal; a card whose answer has not begun
// is decided afresh, so it is typed wherever the terminal lets it be.
func (r *DailyReview) InTerminal(terminal Terminal) { r.inTerminal(terminal, r.flipped) }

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

func (r *DailyReview) VisibleSide() Side {
	if r.flipped || r.answer.Outcome != OutcomePending {
		return SideKeys
	}
	return SideDescription
}

func (r *DailyReview) Flipped() bool { return r.flipped }

// Flip reveals the keys side. A card answered by typing is not flipped.
func (r *DailyReview) Flip() {
	if !r.Done() && !r.AnsweredByTyping() {
		r.flipped = true
	}
}

// TypeKey takes key, one key press in card notation, as the next key of the
// Typed answer to the current card and reports where the answer stands. Once
// it is got or missed it has updated Progress the way the matching self-grade
// does, and the card shows its keys side until Next.
func (r *DailyReview) TypeKey(key string) Outcome {
	outcome := r.typeKey(key)
	if outcome != OutcomePending {
		r.recordFirstAnswerOfTheDay(r.queue[0].Identity(), outcome == OutcomeGotIt)
	}
	return outcome
}

// Next moves on from a Typed answer that has reached its outcome.
func (r *DailyReview) Next() {
	if r.answer.Outcome == OutcomePending {
		return
	}
	r.retireOrRequeue(r.answer.Outcome == OutcomeGotIt)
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

// retireOrRequeue takes the answered card off the head of the queue, back
// onto its end after a miss, and deals the next one.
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

// SelfGrades reports whether the user Self-grades the cards that are
// flipped: a Daily Review does.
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

// PracticeTodaysKeys starts a practice round over Today's keys: a Deck Run,
// description side first, shuffled with the review's random source. It is
// ephemeral like any Deck Run, so its grades never touch Progress. Its cards
// are answered per the review's Answer setting, in the review's terminal.
func (r *DailyReview) PracticeTodaysKeys() *DeckRun {
	run := NewDeckRun(r.TodaysKeys(), r.rng, FirstSideDescription, r.setting)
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
