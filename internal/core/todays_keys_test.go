package core

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestTodaysKeysListsEveryCardIntroducedTodayInIntroductionOrder(t *testing.T) {
	deck := testDeck(40)
	r := pulledReview(t, deck)
	review(t, r, "k3", "k7")

	want := deckKeys(deck[:testRation])
	if got := deckKeys(r.TodaysKeys()); !slices.Equal(got, want) {
		t.Errorf("TodaysKeys() = %v, want %v", got, want)
	}
}

func TestTodaysKeysIsTheSameOnALaterLaunchThatDay(t *testing.T) {
	deck := testDeck(40)
	first := pulledReview(t, deck)
	for range 5 {
		first.Flip()
		first.Grade(true)
	}
	progress := first.Progress()

	want := deckKeys(deck[:5])
	if got := deckKeys(TodaysKeys(deck, progress, day1)); !slices.Equal(got, want) {
		t.Errorf("TodaysKeys on a later launch = %v, want %v", got, want)
	}
	rerun := NewDailyReview(deck, progress, day1, testRation, AnswerFlip, rand.NewPCG(3, 4))
	if !rerun.Done() {
		t.Fatalf("a rerun with nothing Due should be done from the start")
	}
	if got := deckKeys(rerun.TodaysKeys()); !slices.Equal(got, want) {
		t.Errorf("rerun TodaysKeys() = %v, want %v", got, want)
	}
}

func TestTodaysKeysLeavesOutCardsIntroducedOnOtherDaysAndCardsNoLongerInTheDeck(t *testing.T) {
	deck := testDeck(4)
	progress := Progress{
		identity("k0"):   {Box: 2, Due: march(3), Introduced: march(1)},
		identity("k2"):   {Box: 1, Due: march(3), Introduced: march(2)},
		identity("gone"): {Box: 1, Due: march(3), Introduced: march(2)},
	}

	got := deckKeys(TodaysKeys(deck, progress, march(2)))

	if want := []string{"k2"}; !slices.Equal(got, want) {
		t.Errorf("TodaysKeys = %v, want %v", got, want)
	}
}

func TestTodaysKeysIsEmptyOnADayWithNoNewCards(t *testing.T) {
	deck := testDeck(2)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1)

	if got := TodaysKeys(deck, progress, march(2)); len(got) != 0 {
		t.Errorf("TodaysKeys = %v, want none", deckKeys(got))
	}
}

func TestPullingTheNextRationDealsOneMoreRationOfNewCardsThatCountAsIntroducedToday(t *testing.T) {
	deck := testDeck(40)
	r := pulledReview(t, deck)
	review(t, r)

	r.PullNextRation()
	dealt := review(t, r, "k20")

	if want := deckKeys(deck[testRation : 2*testRation]); !slices.Equal(keysOf(dealt[:testRation]), want) {
		t.Errorf("pulled Ration dealt %v, want %v", keysOf(dealt), want)
	}
	for _, a := range dealt {
		if !a.isNew {
			t.Errorf("pulled card %q should be marked New", a.keys)
		}
	}
	want := deckKeys(deck[:2*testRation])
	if got := deckKeys(TodaysKeys(deck, r.Progress(), day1)); !slices.Equal(got, want) {
		t.Errorf("TodaysKeys after pulling = %v, want %v", got, want)
	}
	rerun := NewDailyReview(deck, r.Progress(), day1, testRation, AnswerFlip, rand.NewPCG(3, 4))
	if !rerun.Done() {
		t.Errorf("a rerun the same day should introduce nothing before a pull, got %d cards", rerun.Remaining())
	}
}

func TestPullingTheNextRationTakesWhatIsLeftWhenFewerNewCardsRemain(t *testing.T) {
	deck := testDeck(20)
	r := pulledReview(t, deck)
	review(t, r)

	r.PullNextRation()

	if got := keysOf(review(t, r)); !slices.Equal(got, deckKeys(deck[testRation:])) {
		t.Errorf("pulled Ration dealt %v, want the remaining %v", got, deckKeys(deck[testRation:]))
	}
}

func TestPullingTheNextRationIsInertWhileTheReviewIsUnderway(t *testing.T) {
	r := pulledReview(t, testDeck(40))

	r.PullNextRation()

	if got := r.Remaining(); got != testRation {
		t.Errorf("Remaining() = %d after pulling mid-review, want %d", got, testRation)
	}
}

func TestCaughtUpWhenNothingIsDueAndNoNewCardsRemainShowingTheNextDueDate(t *testing.T) {
	deck := testDeck(3)
	r := pulledReview(t, deck)
	review(t, r, "k1")

	if !r.CaughtUp() {
		t.Fatal("CaughtUp() = false with nothing Due and every card introduced")
	}
	if next, ok := r.NextDue(); !ok || next != march(2) {
		t.Errorf("NextDue() = %v, %v, want %v (the missed card)", next, ok, march(2))
	}
}

func TestNotCaughtUpWhileNewCardsRemainOrCardsAreStillDue(t *testing.T) {
	deck := testDeck(20)
	r := NewDailyReview(deck, Progress{}, day1, testRation, AnswerFlip, rand.NewPCG(1, 2))
	if r.CaughtUp() {
		t.Error("CaughtUp() = true before the first pull with New cards left in the Deck")
	}
	r.PullNextRation()
	if r.CaughtUp() {
		t.Error("CaughtUp() = true while the review is underway")
	}
	review(t, r)
	if r.CaughtUp() {
		t.Error("CaughtUp() = true with New cards left in the Deck")
	}

	r.PullNextRation()
	review(t, r)
	if !r.CaughtUp() {
		t.Error("CaughtUp() = false after the last New cards were pulled and reviewed")
	}
}

func TestCaughtUpOnALaterDayWhenEverythingIsReviewedAndNothingIsDue(t *testing.T) {
	deck := testDeck(2)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1)

	r := NewDailyReview(deck, progress, march(2), testRation, AnswerFlip, rand.NewPCG(1, 2))

	if !r.Done() || !r.CaughtUp() {
		t.Fatalf("Done() = %v, CaughtUp() = %v, want both true", r.Done(), r.CaughtUp())
	}
	if next, ok := r.NextDue(); !ok || next != march(3) {
		t.Errorf("NextDue() = %v, %v, want %v", next, ok, march(3))
	}
}

func TestTodaysKeysAndThePulledRationFollowTheIntroductionOrderByTierAndPack(t *testing.T) {
	deck := assembled(t,
		pack("vim", LayerBase, tieredCards("vr", TierRare, 2), tieredCards("ve", TierEssential, 2)),
		pack("lazyvim", LayerShipped, tieredCards("le", TierEssential, 2), tieredCards("lu", TierUseful, 2)),
	)
	r := NewDailyReview(deck, Progress{}, day1, 4, AnswerFlip, rand.NewPCG(1, 2))

	r.PullNextRation()
	first := keysOf(review(t, r))
	r.PullNextRation()
	second := keysOf(review(t, r))

	if want := []string{"ve1", "ve2", "le1", "le2"}; !slices.Equal(first, want) {
		t.Errorf("first pulled Ration dealt %v, want %v", first, want)
	}
	if want := []string{"lu1", "lu2", "vr1", "vr2"}; !slices.Equal(second, want) {
		t.Errorf("second pulled Ration dealt %v, want %v", second, want)
	}
	want := []string{"ve1", "ve2", "le1", "le2", "lu1", "lu2", "vr1", "vr2"}
	if got := deckKeys(TodaysKeys(deck, r.Progress(), day1)); !slices.Equal(got, want) {
		t.Errorf("TodaysKeys = %v, want %v", got, want)
	}
}

func TestNextRationSizeIsTheRationOrWhatIsLeftOfTheNewCards(t *testing.T) {
	deck := testDeck(20)
	r := NewDailyReview(deck, Progress{}, day1, testRation, AnswerFlip, rand.NewPCG(1, 2))
	if got := r.NextRationSize(); got != testRation {
		t.Errorf("NextRationSize() before any pull = %d, want %d", got, testRation)
	}

	r.PullNextRation()
	review(t, r)
	if got := r.NextRationSize(); got != 5 {
		t.Errorf("NextRationSize() with 5 New cards left = %d, want 5", got)
	}

	r.PullNextRation()
	review(t, r)
	if got := r.NextRationSize(); got != 0 {
		t.Errorf("NextRationSize() with no New cards left = %d, want 0", got)
	}
}
