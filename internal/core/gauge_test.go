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

func TestGaugeOfAFreshStartIsNothingDueAndTheRationNew(t *testing.T) {
	deck := testDeck(40)
	deck[0].Tier, deck[1].Tier = TierEssential, TierEssential

	got := Summarize(deck, Progress{}, day1, testRation)

	want := Gauge{Due: 0, New: testRation, EssentialKnown: 0, EssentialTotal: 2}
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

	got := Summarize(deck, progress, today, testRation)

	want := Gauge{Due: 3, New: 2, EssentialKnown: 2, EssentialTotal: 4}
	if got != want {
		t.Errorf("Summarize = %+v, want %+v", got, want)
	}
}

func TestGaugeNewCountsWhatIsLeftOfTodaysRation(t *testing.T) {
	deck := testDeck(40)
	_, progress := reviewOn(t, deck, Progress{}, day1)

	if got := Summarize(deck, progress, day1, 20).New; got != 20-testRation {
		t.Errorf("New after introducing %d today with a Ration of 20 = %d, want %d", testRation, got, 20-testRation)
	}
	if got := Summarize(deck, progress, day1, 10).New; got != 0 {
		t.Errorf("New once the Ration is spent = %d, want 0", got)
	}
	if got := Summarize(deck, progress, day1.AddDays(1), 10).New; got != 10 {
		t.Errorf("New on the next day = %d, want the Ration of 10", got)
	}
}

func TestGaugeMatchesWhatTheDailyReviewDeals(t *testing.T) {
	deck := testDeck(30)
	_, progress := reviewOn(t, deck, Progress{}, day1, "k3", "k7")
	today := NewDate(2026, time.March, 3)

	gauge := Summarize(deck, progress, today, testRation)
	r := NewDailyReview(deck, progress, today, testRation, rand.NewPCG(1, 2))
	dealt := review(t, r)

	newDealt := 0
	for _, a := range dealt {
		if a.isNew {
			newDealt++
		}
	}
	if gauge.Due != len(dealt)-newDealt || gauge.New != newDealt {
		t.Errorf("gauge = %+v, but the review dealt %d Due and %d New", gauge, len(dealt)-newDealt, newDealt)
	}
}

func TestGaugeNewIgnoresCardsIntroducedTodayThatAreNoLongerInTheDeck(t *testing.T) {
	deck := testDeck(40)
	_, progress := reviewOn(t, deck, Progress{}, day1)

	if got := Summarize(deck[testRation:], progress, day1, testRation).New; got != testRation {
		t.Errorf("New with today's New cards gone from the Deck = %d, want the whole Ration of %d", got, testRation)
	}
}
