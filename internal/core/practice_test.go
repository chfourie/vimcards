package core

import (
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

// practise drives a whole practice round as a frontend would, grading every
// card dealt with gotIt, and returns the keys dealt in order.
func practise(t *testing.T, run *DeckRun, gotIt func(keys string) bool) []string {
	t.Helper()
	var dealt []string
	for !run.Done() {
		card, _ := run.Current()
		if run.VisibleSide() != SideDescription {
			t.Fatalf("card %q must be dealt description side first", card.Keys)
		}
		dealt = append(dealt, card.Keys)
		run.Flip()
		run.Grade(gotIt(card.Keys))
		if len(dealt) > 10_000 {
			t.Fatal("practice round never ended")
		}
	}
	return dealt
}

func gotAll(string) bool { return true }

func sorted(keys []string) []string {
	out := slices.Clone(keys)
	slices.Sort(out)
	return out
}

func TestAPracticeRoundDealsExactlyTodaysKeysWithoutChangingProgress(t *testing.T) {
	deck := testDeck(40)
	r := pulledReview(t, deck)
	review(t, r, "k3", "k7")
	before := r.Progress()

	dealt := practise(t, r.PracticeTodaysCards(), gotAll)

	if got, want := sorted(dealt), sorted(deckKeys(r.TodaysKeys())); !slices.Equal(got, want) {
		t.Errorf("practice dealt %v, want each of Today's keys once: %v", got, want)
	}
	if !maps.Equal(r.Progress(), before) {
		t.Errorf("a practice round changed Progress")
	}
}

func TestMissedCardsInAPracticeRoundAreRequeuedButProgressIsUntouched(t *testing.T) {
	deck := testDeck(40)
	r := pulledReview(t, deck)
	review(t, r)
	before := r.Progress()
	todays := deckKeys(r.TodaysKeys())

	missedOnce := map[string]bool{}
	missFirstTime := func(keys string) bool {
		if missedOnce[keys] {
			return true
		}
		missedOnce[keys] = true
		return false
	}
	run := r.PracticeTodaysCards()
	dealt := practise(t, run, missFirstTime)

	if len(dealt) != 2*len(todays) || run.Requeued() != len(todays) {
		t.Errorf("missing every card once dealt %d cards with %d re-queues, want %d and %d",
			len(dealt), run.Requeued(), 2*len(todays), len(todays))
	}
	if !maps.Equal(r.Progress(), before) {
		t.Errorf("missing every card in a practice round changed Progress")
	}
}

func TestPracticeRoundsCanBeRepeatedAndEachIsShuffledAfresh(t *testing.T) {
	deck := testDeck(40)
	r := pulledReview(t, deck)
	review(t, r)
	before := r.Progress()
	todays := sorted(deckKeys(r.TodaysKeys()))

	var rounds [][]string
	for range 3 {
		dealt := practise(t, r.PracticeTodaysCards(), gotAll)
		if !slices.Equal(sorted(dealt), todays) {
			t.Fatalf("a repeated practice round dealt %v, want %v", dealt, todays)
		}
		rounds = append(rounds, dealt)
	}
	if slices.Equal(rounds[0], rounds[1]) && slices.Equal(rounds[1], rounds[2]) {
		t.Errorf("three practice rounds dealt the same order %v; each should be shuffled afresh", rounds[0])
	}
	if !maps.Equal(r.Progress(), before) {
		t.Errorf("repeated practice rounds changed Progress")
	}
	if !r.Done() || r.NextRationSize() != testRation {
		t.Errorf("practice changed the review: done=%v next Ration %d", r.Done(), r.NextRationSize())
	}
}

func TestAPracticeRoundIsShuffledWithTheInjectedRandomSource(t *testing.T) {
	deck := testDeck(40)
	deal := func() []string {
		r := pulledReview(t, deck)
		review(t, r)
		return practise(t, r.PracticeTodaysCards(), gotAll)
	}
	first, second := deal(), deal()
	if !slices.Equal(first, second) {
		t.Errorf("the same seed dealt %v then %v", first, second)
	}
	if slices.Equal(first, deckKeys(deck[:testRation])) {
		t.Errorf("practice dealt Today's keys in introduction order; want them shuffled")
	}
}

func TestALaterLaunchTheSameDayPractisesTheSameCards(t *testing.T) {
	deck := testDeck(40)
	first := pulledReview(t, deck)
	review(t, first, "k2")
	progress := first.Progress()

	later := NewDailyReview(deck, progress, day1, testRation, AnswerFlip, rand.NewPCG(5, 6))
	dealt := practise(t, later.PracticeTodaysCards(), gotAll)

	if got, want := sorted(dealt), sorted(deckKeys(deck[:testRation])); !slices.Equal(got, want) {
		t.Errorf("a later launch practised %v, want %v", got, want)
	}
	if !maps.Equal(later.Progress(), progress) {
		t.Errorf("practice on a later launch changed Progress")
	}
}

func TestAPracticeRoundBeforeAnyCardWasAnsweredTodayIsEmpty(t *testing.T) {
	r := NewDailyReview(testDeck(5), Progress{}, day1, testRation, AnswerFlip, rand.NewPCG(1, 2))
	if !r.PracticeTodaysCards().Done() {
		t.Errorf("practice before any card was answered today should hold no cards")
	}
}
