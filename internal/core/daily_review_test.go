package core

import (
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

const testRation = 15

func march(day int) Date { return NewDate(2026, time.March, day) }

var day1 = march(1)

func identity(keys string) Identity { return Identity{Mode: ModeNormal, Keys: keys} }

// answer is one card as a frontend saw it dealt during a Daily Review.
type answer struct {
	keys  string
	isNew bool
}

// review drives a whole Daily Review exactly as a frontend would (current
// card -> flip -> grade until done) and returns what was dealt, in order.
// missFirst names cards to miss the first time they are dealt; everything
// else, including their re-queues, is got.
func review(t *testing.T, r *DailyReview, missFirst ...string) []answer {
	t.Helper()
	toMiss := map[string]bool{}
	for _, keys := range missFirst {
		toMiss[keys] = true
	}
	var dealt []answer
	for !r.Done() {
		card, ok := r.Current()
		if !ok {
			t.Fatal("Current() reported no card while the review is not done")
		}
		if r.Flipped() || r.VisibleSide() != SideDescription {
			t.Fatalf("card %q must be dealt description side first", card.Keys)
		}
		dealt = append(dealt, answer{keys: card.Keys, isNew: r.CurrentIsNew()})
		r.Flip()
		if !r.Flipped() || r.VisibleSide() != SideKeys {
			t.Fatalf("Flip() must reveal the keys side of %q", card.Keys)
		}
		r.Grade(!toMiss[card.Keys])
		delete(toMiss, card.Keys)
		if len(dealt) > 10_000 {
			t.Fatal("review never ended")
		}
	}
	return dealt
}

// reviewOn runs one day's whole Daily Review over deck without pulling any
// New cards and returns what was dealt plus the Progress to carry into the
// next day.
func reviewOn(t *testing.T, deck Deck, progress Progress, today Date, missFirst ...string) ([]answer, Progress) {
	t.Helper()
	r := NewDailyReview(deck, progress, today, testRation, AnswerFlip, rand.NewPCG(1, 2))
	dealt := review(t, r, missFirst...)
	return dealt, r.Progress()
}

// meetNewCardsOn runs one day's whole Daily Review over deck, then pulls the
// next Ration once and reviews it, returning everything dealt plus the
// Progress to carry into the next day.
func meetNewCardsOn(t *testing.T, deck Deck, progress Progress, today Date, missFirst ...string) ([]answer, Progress) {
	t.Helper()
	r := NewDailyReview(deck, progress, today, testRation, AnswerFlip, rand.NewPCG(1, 2))
	dealt := review(t, r, missFirst...)
	r.PullNextRation()
	dealt = append(dealt, review(t, r, missFirst...)...)
	return dealt, r.Progress()
}

// pulledReview starts a Daily Review with nothing Due and pulls the first
// Ration, as a frontend does from Today's keys.
func pulledReview(t *testing.T, deck Deck) *DailyReview {
	t.Helper()
	r := NewDailyReview(deck, Progress{}, day1, testRation, AnswerFlip, rand.NewPCG(1, 2))
	if !r.Done() {
		t.Fatalf("a first Daily Review dealt %d cards before any pull, want none", r.Remaining())
	}
	r.PullNextRation()
	return r
}

func keysOf(dealt []answer) []string {
	keys := make([]string, len(dealt))
	for i, a := range dealt {
		keys[i] = a.keys
	}
	return keys
}

func TestADailyReviewNeverIntroducesNewCardsByItself(t *testing.T) {
	deck := testDeck(40)

	first := NewDailyReview(deck, Progress{}, day1, testRation, AnswerFlip, rand.NewPCG(1, 2))
	if !first.Done() {
		t.Errorf("the very first Daily Review dealt %d cards, want none until a pull", first.Remaining())
	}

	_, progress := meetNewCardsOn(t, deck, Progress{}, day1)
	dealt, _ := reviewOn(t, deck, progress, march(3))
	for _, a := range dealt {
		if a.isNew {
			t.Errorf("a later day's review dealt New card %q without a pull", a.keys)
		}
	}
	if len(dealt) != testRation {
		t.Errorf("on the day the first Ration is Due dealt %d cards, want just those %d", len(dealt), testRation)
	}
}

func TestPullingTheNextRationIntroducesTheRationOfNewCardsInDeckOrder(t *testing.T) {
	deck := testDeck(40)

	dealt, _ := meetNewCardsOn(t, deck, Progress{}, day1)

	if len(dealt) != testRation {
		t.Fatalf("dealt %d cards on the first pull, want the Ration of %d", len(dealt), testRation)
	}
	for i, a := range dealt {
		if want := deck[i].Keys; a.keys != want {
			t.Errorf("card %d dealt = %q, want %q (Deck order)", i, a.keys, want)
		}
		if !a.isNew {
			t.Errorf("card %q should be marked New", a.keys)
		}
	}
}

func assertProgress(t *testing.T, progress Progress, keys string, want CardProgress) {
	t.Helper()
	got, ok := progress[identity(keys)]
	if !ok {
		t.Errorf("card %q has no Progress, want %+v", keys, want)
		return
	}
	if got != want {
		t.Errorf("Progress of %q = %+v, want %+v", keys, got, want)
	}
}

func TestNewCardGotOnFirstSightStartsInBoxTwoDueInTwoDays(t *testing.T) {
	_, progress := meetNewCardsOn(t, testDeck(3), Progress{}, day1)

	assertProgress(t, progress, "k0", CardProgress{Box: 2, Due: march(3), Introduced: march(1)})
}

func TestNewCardMissedStartsInBoxOneDueTomorrow(t *testing.T) {
	_, progress := meetNewCardsOn(t, testDeck(3), Progress{}, day1, "k1")

	assertProgress(t, progress, "k1", CardProgress{Box: 1, Due: march(2), Introduced: march(1)})
	assertProgress(t, progress, "k0", CardProgress{Box: 2, Due: march(3), Introduced: march(1)})
}

func TestCardGotEveryTimeItIsDueClimbsTheBoxesWithDoublingWaits(t *testing.T) {
	deck := testDeck(1)
	_, progress := meetNewCardsOn(t, deck, Progress{}, march(1))

	days := []struct {
		today   Date
		wantBox int
		wantDue Date
	}{
		{march(3), 3, march(7)},
		{march(7), 4, march(15)},
		{march(15), 5, march(31)},
		{march(31), 5, NewDate(2026, time.April, 16)},
	}
	for _, day := range days {
		var dealt []answer
		dealt, progress = reviewOn(t, deck, progress, day.today)

		if len(dealt) != 1 || dealt[0].isNew {
			t.Fatalf("on %v dealt %+v, want the one Due card, not marked New", day.today, dealt)
		}
		assertProgress(t, progress, "k0",
			CardProgress{Box: day.wantBox, Due: day.wantDue, Introduced: march(1)})
	}
}

func TestReviewedCardMissedReturnsToBoxOneDueTomorrow(t *testing.T) {
	deck := testDeck(1)
	progress := Progress{identity("k0"): {Box: 4, Due: march(10), Introduced: march(1)}}

	_, progress = reviewOn(t, deck, progress, march(10), "k0")

	assertProgress(t, progress, "k0", CardProgress{Box: 1, Due: march(11), Introduced: march(1)})
}

func TestMissedCardsAreRequeuedUntilEachHasBeenGotOnce(t *testing.T) {
	r := pulledReview(t, testDeck(3))
	if got := r.Remaining(); got != 3 {
		t.Fatalf("Remaining() at the start = %d, want 3", got)
	}

	r.Flip()
	r.Grade(false)

	if got := r.Remaining(); got != 3 {
		t.Errorf("Remaining() after a miss = %d, want 3 (the card is re-queued)", got)
	}
	if got := r.Requeued(); got != 1 {
		t.Errorf("Requeued() after a miss = %d, want 1", got)
	}

	dealt := keysOf(review(t, r))

	if want := []string{"k1", "k2", "k0"}; !slices.Equal(dealt, want) {
		t.Errorf("after missing k0 the rest dealt = %v, want %v (missed card at the end)", dealt, want)
	}
	if r.Remaining() != 0 || r.Requeued() != 1 {
		t.Errorf("at the end Remaining() = %d, Requeued() = %d; want 0 and 1", r.Remaining(), r.Requeued())
	}
	if _, ok := r.Current(); ok {
		t.Error("Current() should report no card once the review is done")
	}
}

func TestOnlyTheFirstAnswerOfTheDayChangesProgress(t *testing.T) {
	deck := testDeck(2)
	progress := Progress{identity("k0"): {Box: 3, Due: march(5), Introduced: march(1)}}
	r := NewDailyReview(deck, progress, march(5), testRation, AnswerFlip, rand.NewPCG(1, 2))

	r.Flip()
	r.Grade(false) // k0, Due: first answer of the day is a miss
	afterDueAnswer := r.Progress()
	r.Flip()
	r.Grade(false) // k0 again: re-queued answers no longer count
	review(t, r)   // got on its second re-queue
	if got := r.Progress(); !maps.Equal(got, afterDueAnswer) {
		t.Errorf("Progress after re-queued answers = %+v, want it unchanged from %+v", got, afterDueAnswer)
	}

	r.PullNextRation()
	r.Flip()
	r.Grade(false) // k1, New: first answer of the day is a miss
	afterNewAnswer := r.Progress()
	review(t, r) // got on its re-queue
	if got := r.Progress(); !maps.Equal(got, afterNewAnswer) {
		t.Errorf("Progress after a re-queued New card = %+v, want it unchanged from %+v", got, afterNewAnswer)
	}
	assertProgress(t, r.Progress(), "k0", CardProgress{Box: 1, Due: march(6), Introduced: march(1)})
	assertProgress(t, r.Progress(), "k1", CardProgress{Box: 1, Due: march(6), Introduced: march(5)})
}

// dueProgress gives the first n cards of deck Progress that is Due on due.
func dueProgress(deck Deck, n int, due Date) Progress {
	progress := Progress{}
	for _, card := range deck[:n] {
		progress[card.Identity()] = CardProgress{Box: 1, Due: due, Introduced: due.AddDays(-1)}
	}
	return progress
}

func TestDailyReviewDealsEveryDueCardShuffledAndPullsNewCardsInDeckOrder(t *testing.T) {
	deck := testDeck(30)
	progress := dueProgress(deck, 20, march(5))
	dealtWith := func(seed uint64) []answer {
		r := NewDailyReview(deck, progress, march(5), testRation, AnswerFlip, rand.NewPCG(seed, seed))
		dealt := review(t, r)
		if len(dealt) != 20 {
			t.Fatalf("dealt %d cards before a pull, want only the 20 Due", len(dealt))
		}
		r.PullNextRation()
		return append(dealt, review(t, r)...)
	}

	a1, a2, b := dealtWith(1), dealtWith(1), dealtWith(42)

	if len(a1) != 30 {
		t.Fatalf("dealt %d cards, want 20 Due + 10 New pulled", len(a1))
	}
	dueKeys, newKeys := keysOf(a1[:20]), keysOf(a1[20:])
	for _, a := range a1[:20] {
		if a.isNew {
			t.Errorf("Due card %q must not be marked New", a.keys)
		}
	}
	if !slices.Equal(slices.Sorted(slices.Values(dueKeys)), slices.Sorted(slices.Values(deckKeys(deck[:20])))) {
		t.Errorf("the first 20 cards dealt = %v, want exactly the Due cards", dueKeys)
	}
	if want := deckKeys(deck[20:]); !slices.Equal(newKeys, want) {
		t.Errorf("New cards dealt = %v, want Deck order %v", newKeys, want)
	}
	if !slices.Equal(keysOf(a1), keysOf(a2)) {
		t.Error("the same random source must deal the same order")
	}
	if slices.Equal(keysOf(a1[:20]), keysOf(b[:20])) {
		t.Error("different random sources dealt the Due cards identically; they do not appear shuffled")
	}
	if !slices.Equal(keysOf(b[20:]), newKeys) {
		t.Error("New cards must stay in Deck order whatever the random source")
	}
}

func deckKeys(deck Deck) []string {
	keys := make([]string, len(deck))
	for i, card := range deck {
		keys[i] = card.Keys
	}
	return keys
}

func TestRerunningTheSameDayIntroducesNoNewCardsByItself(t *testing.T) {
	deck := testDeck(40)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1)

	dealt, _ := reviewOn(t, deck, progress, day1)

	if len(dealt) != 0 {
		t.Errorf("a same-day rerun dealt %v, want nothing until the next pull", keysOf(dealt))
	}
}

func TestEveryPullTheSameDayBringsAnotherWholeRation(t *testing.T) {
	deck := testDeck(40)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1)

	dealt, _ := meetNewCardsOn(t, deck, progress, day1)

	if want := deckKeys(deck[testRation : 2*testRation]); !slices.Equal(keysOf(dealt), want) {
		t.Errorf("a second pull the same day dealt %v, want another whole Ration %v", keysOf(dealt), want)
	}
}

func TestEachPullBringsTheRationTheReviewWasStartedWith(t *testing.T) {
	deck := testDeck(40)
	smallerRation := 5
	r := NewDailyReview(deck, Progress{}, day1, smallerRation, AnswerFlip, rand.NewPCG(1, 2))

	r.PullNextRation()

	if want := deckKeys(deck[:smallerRation]); !slices.Equal(keysOf(review(t, r)), want) {
		t.Errorf("a pull with a Ration of %d did not deal %v", smallerRation, want)
	}
}

func TestQuittingMidPullLeavesTheUnansweredCardsNewForTheNextPull(t *testing.T) {
	deck := testDeck(40)
	r := pulledReview(t, deck)
	for range 6 {
		r.Flip()
		r.Grade(true)
	}

	rerun, _ := reviewOn(t, deck, r.Progress(), day1)
	pulled, _ := meetNewCardsOn(t, deck, r.Progress(), day1)

	if len(rerun) != 0 {
		t.Errorf("after quitting 6 New cards in, the rerun dealt %v before a pull, want nothing", keysOf(rerun))
	}
	if want := deckKeys(deck[6 : 6+testRation]); !slices.Equal(keysOf(pulled), want) {
		t.Errorf("after quitting 6 New cards in, the next pull dealt %v, want %v", keysOf(pulled), want)
	}
}

func TestTheNextDayStartsWithNoNewCardsUntilThePull(t *testing.T) {
	deck := testDeck(40)
	_, progress := meetNewCardsOn(t, deck, Progress{}, march(1))

	r := NewDailyReview(deck, progress, march(2), testRation, AnswerFlip, rand.NewPCG(1, 2))
	if !r.Done() {
		t.Fatalf("the second day dealt %d cards with nothing Due, want none until a pull", r.Remaining())
	}
	r.PullNextRation()

	if want := deckKeys(deck[15:30]); !slices.Equal(keysOf(review(t, r)), want) {
		t.Errorf("the second day's pull did not deal the next Ration %v", want)
	}
}

func TestEverythingThatBecameDueOverSkippedDaysIsDealtOnReturn(t *testing.T) {
	deck := testDeck(4)
	progress := Progress{
		identity("k0"): {Box: 1, Due: march(2), Introduced: march(1)},
		identity("k1"): {Box: 2, Due: march(3), Introduced: march(1)},
		identity("k2"): {Box: 3, Due: march(9), Introduced: march(1)},
		identity("k3"): {Box: 4, Due: march(10), Introduced: march(1)},
	}

	dealt, after := reviewOn(t, deck, progress, march(9))

	got := slices.Sorted(slices.Values(keysOf(dealt)))
	if want := []string{"k0", "k1", "k2"}; !slices.Equal(got, want) {
		t.Errorf("after a week away dealt %v, want every card Due on or before today: %v", got, want)
	}
	assertProgress(t, after, "k0", CardProgress{Box: 2, Due: march(11), Introduced: march(1)})
	assertProgress(t, after, "k3", CardProgress{Box: 4, Due: march(10), Introduced: march(1)})
}

func TestGradeIsInertBeforeTheCardIsFlipped(t *testing.T) {
	r := pulledReview(t, testDeck(3))
	before, _ := r.Current()

	r.Grade(true)

	if after, ok := r.Current(); !ok || after.Keys != before.Keys {
		t.Error("Grade() before Flip() must not advance the review")
	}
	if len(r.Progress()) != 0 {
		t.Errorf("Grade() before Flip() must not change Progress, got %+v", r.Progress())
	}
}

func TestAMissedNewCardIsStillMarkedNewWhenItComesBackRequeued(t *testing.T) {
	r := pulledReview(t, testDeck(1))

	dealt := review(t, r, "k0")

	if want := []answer{{"k0", true}, {"k0", true}}; !slices.Equal(dealt, want) {
		t.Errorf("dealt %+v, want the New card twice, marked New both times", dealt)
	}
}

func TestDailyReviewLeavesTheProgressItWasStartedWithUntouched(t *testing.T) {
	started := Progress{identity("k0"): {Box: 2, Due: march(3), Introduced: march(1)}}

	reviewOn(t, testDeck(3), started, march(3))

	want := Progress{identity("k0"): {Box: 2, Due: march(3), Introduced: march(1)}}
	if !maps.Equal(started, want) {
		t.Errorf("the caller's Progress was changed to %+v", started)
	}
}

func TestProgressForCardsNoLongerInTheDeckIsKeptAndNeverDealt(t *testing.T) {
	gone := CardProgress{Box: 3, Due: march(2), Introduced: march(1)}
	progress := Progress{identity("no longer in the deck"): gone}

	dealt, after := meetNewCardsOn(t, testDeck(2), progress, march(5))

	if want := []string{"k0", "k1"}; !slices.Equal(keysOf(dealt), want) {
		t.Errorf("dealt %v, want only the Deck's own cards %v", keysOf(dealt), want)
	}
	assertProgress(t, after, "no longer in the deck", gone)
}

func TestProgressFollowsModeAndKeysNotTheDescription(t *testing.T) {
	progress := Progress{identity("dd"): {Box: 2, Due: march(3), Introduced: march(1)}}
	deck := Deck{
		{Mode: ModeNormal, Keys: "dd", Description: "reworded since it was introduced"},
		{Mode: ModeVisual, Keys: "dd", Description: "same keys in another mode"},
	}

	r := NewDailyReview(deck, progress, march(3), testRation, AnswerFlip, rand.NewPCG(1, 2))
	var dealt []answer
	gotEveryCard := func() {
		for !r.Done() {
			card, _ := r.Current()
			dealt = append(dealt, answer{keys: string(card.Mode) + " " + card.Keys, isNew: r.CurrentIsNew()})
			r.Flip()
			r.Grade(true)
		}
	}
	gotEveryCard()
	r.PullNextRation()
	gotEveryCard()

	if want := []answer{{"normal dd", false}, {"visual dd", true}}; !slices.Equal(dealt, want) {
		t.Errorf("dealt %+v, want the reworded card as Due and the other mode's card as New", dealt)
	}
}

func TestDailyReviewAcrossSeveralDays(t *testing.T) {
	deck := testDeck(20)
	var dealt []answer

	// Day 1: nothing is Due; the first pull brings 15 New cards and k3 is missed.
	r := NewDailyReview(deck, Progress{}, march(1), testRation, AnswerFlip, rand.NewPCG(1, 2))
	if !r.Done() {
		t.Fatalf("day 1 dealt %d cards before a pull, want none", r.Remaining())
	}
	r.PullNextRation()
	dealt = review(t, r, "k3")
	if want := append(deckKeys(deck[:15]), "k3"); !slices.Equal(keysOf(dealt), want) {
		t.Fatalf("day 1 dealt %v, want %v", keysOf(dealt), want)
	}
	progress := r.Progress()
	assertProgress(t, progress, "k3", CardProgress{Box: 1, Due: march(2), Introduced: march(1)})
	assertProgress(t, progress, "k0", CardProgress{Box: 2, Due: march(3), Introduced: march(1)})

	// Day 2: only the missed card is Due, and no pull is made.
	dealt, progress = reviewOn(t, deck, progress, march(2))
	if want := []answer{{"k3", false}}; !slices.Equal(dealt, want) {
		t.Fatalf("day 2 dealt %+v, want %+v", dealt, want)
	}
	assertProgress(t, progress, "k3", CardProgress{Box: 2, Due: march(4), Introduced: march(1)})
	if got := TodaysKeys(deck, progress, march(2)); len(got) != 0 {
		t.Errorf("day 2 Today's keys = %v, want none without a pull", deckKeys(got))
	}

	// Day 3: the 14 cards got on day 1 are Due and k0 is missed; then the pull
	// brings the last 5 New cards.
	r = NewDailyReview(deck, progress, march(3), testRation, AnswerFlip, rand.NewPCG(1, 2))
	dealt = review(t, r, "k0")
	if len(dealt) != 15 || dealt[len(dealt)-1].keys != "k0" {
		t.Fatalf("day 3 dealt %v, want the 14 Due cards and k0 again at the end", keysOf(dealt))
	}
	for _, a := range dealt {
		if a.isNew {
			t.Errorf("day 3: %q marked New before the pull", a.keys)
		}
	}
	r.PullNextRation()
	dealt = review(t, r)
	if want := deckKeys(deck[15:]); !slices.Equal(keysOf(dealt), want) {
		t.Fatalf("day 3 pull dealt %v, want %v", keysOf(dealt), want)
	}
	if !r.CaughtUp() {
		t.Error("day 3: CaughtUp() = false once every card is introduced and nothing is Due")
	}
	progress = r.Progress()
	assertProgress(t, progress, "k0", CardProgress{Box: 1, Due: march(4), Introduced: march(1)})
	assertProgress(t, progress, "k1", CardProgress{Box: 3, Due: march(7), Introduced: march(1)})
	assertProgress(t, progress, "k15", CardProgress{Box: 2, Due: march(5), Introduced: march(3)})

	// Day 4: k0 (missed yesterday) and k3.
	dealt, progress = reviewOn(t, deck, progress, march(4))
	if got, want := slices.Sorted(slices.Values(keysOf(dealt))), []string{"k0", "k3"}; !slices.Equal(got, want) {
		t.Fatalf("day 4 dealt %v, want %v", got, want)
	}
	assertProgress(t, progress, "k0", CardProgress{Box: 2, Due: march(6), Introduced: march(1)})
	assertProgress(t, progress, "k3", CardProgress{Box: 3, Due: march(8), Introduced: march(1)})

	// Day 5: the 5 cards introduced on day 3.
	dealt, progress = reviewOn(t, deck, progress, march(5))
	if got, want := slices.Sorted(slices.Values(keysOf(dealt))), []string{"k15", "k16", "k17", "k18", "k19"}; !slices.Equal(got, want) {
		t.Fatalf("day 5 dealt %v, want %v", got, want)
	}
	assertProgress(t, progress, "k15", CardProgress{Box: 3, Due: march(9), Introduced: march(3)})

	// Day 6: only k0; a pull brings nothing, as no New cards remain.
	r = NewDailyReview(deck, progress, march(6), testRation, AnswerFlip, rand.NewPCG(1, 2))
	if got := keysOf(review(t, r)); !slices.Equal(got, []string{"k0"}) {
		t.Fatalf("day 6 dealt %v, want [k0]", got)
	}
	r.PullNextRation()
	if !r.Done() || !r.CaughtUp() {
		t.Errorf("day 6: a pull with no New cards left dealt %d cards", r.Remaining())
	}
	if next, ok := r.NextDue(); !ok || next != march(7) {
		t.Errorf("day 6 NextDue() = %v, %v, want %v", next, ok, march(7))
	}
}

func TestGradeReportsWhetherItTookEffect(t *testing.T) {
	r := pulledReview(t, testDeck(1))

	if r.Grade(true) {
		t.Error("Grade() before Flip() reported taking effect")
	}
	r.Flip()
	if !r.Grade(true) {
		t.Error("Grade() of a flipped card reported no effect")
	}
	r.Flip()
	if r.Grade(true) {
		t.Error("Grade() of a finished review reported taking effect")
	}
}
