package core

import (
	"math/rand/v2"
	"testing"
	"time"
)

func tieredDeck(tiers ...Tier) Deck {
	deck := testDeck(len(tiers))
	for i, tier := range tiers {
		deck[i].Tier = tier
	}
	return deck
}

func TestGaugeOfAFreshStartIsNothingDueAndEveryCardNew(t *testing.T) {
	deck := testDeck(40)
	deck[0].Tier, deck[1].Tier = TierEssential, TierEssential

	got := Summarize(deck, Progress{}, day1)

	want := Gauge{Due: 0, New: 40, EssentialKnown: 0, EssentialTotal: 2}
	if got != want {
		t.Errorf("Summarize = %+v, want %+v", got, want)
	}
}

func TestGaugeCountsDueCardsAndKnownEssentialCards(t *testing.T) {
	deck := tieredDeck(TierEssential, TierEssential, TierEssential, TierEssential, TierUseful, TierUseful)
	today := march(10)
	progress := Progress{
		identity("k0"):   {Box: 3, Due: march(12), Introduced: march(1)}, // essential, Known, not Due
		identity("k1"):   {Box: 5, Due: march(10), Introduced: march(1)}, // essential, Known, Due today
		identity("k2"):   {Box: 2, Due: march(9), Introduced: march(1)},  // essential, not Known, overdue
		identity("k4"):   {Box: 4, Due: march(8), Introduced: march(1)},  // useful, Known, overdue
		identity("gone"): {Box: 5, Due: march(1), Introduced: march(1)},  // orphan: not in the Deck
	}

	got := Summarize(deck, progress, today)

	want := Gauge{Due: 3, New: 2, EssentialKnown: 2, EssentialTotal: 4}
	if got != want {
		t.Errorf("Summarize = %+v, want %+v", got, want)
	}
}

func TestGaugeNewCountsTheNewCardsLeftInTheDeck(t *testing.T) {
	deck := testDeck(40)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1)

	if got := Summarize(deck, progress, day1).New; got != 40-testRation {
		t.Errorf("New after meeting %d cards = %d, want %d", testRation, got, 40-testRation)
	}
	if got := Summarize(deck, progress, day1.AddDays(1)).New; got != 40-testRation {
		t.Errorf("New on the next day = %d, want still %d", got, 40-testRation)
	}

	_, progress = meetNewCardsOn(t, deck, progress, day1)
	if got := Summarize(deck, progress, day1).New; got != 40-2*testRation {
		t.Errorf("New after a second pull = %d, want %d", got, 40-2*testRation)
	}
}

func TestGaugeMatchesWhatTheDailyReviewDealsAndWhatPullsCanBring(t *testing.T) {
	deck := testDeck(30)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1, "k3", "k7")
	today := NewDate(2026, time.March, 3)

	gauge := Summarize(deck, progress, today)
	r := NewDailyReview(deck, progress, today, testRation, AnswerFlip, rand.NewPCG(1, 2))
	dealt := review(t, r)
	newPulled := 0
	for !r.CaughtUp() {
		r.PullNextRation()
		newPulled += len(review(t, r))
	}

	if gauge.Due != len(dealt) || gauge.New != newPulled {
		t.Errorf("gauge = %+v, but the review dealt %d Due and pulls brought %d New", gauge, len(dealt), newPulled)
	}
}

func TestGaugeNewIgnoresCardsIntroducedTodayThatAreNoLongerInTheDeck(t *testing.T) {
	deck := testDeck(40)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1)

	if got := Summarize(deck[testRation:], progress, day1).New; got != 40-testRation {
		t.Errorf("New with today's New cards gone from the Deck = %d, want %d", got, 40-testRation)
	}
}
