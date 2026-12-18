package core

import (
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestTodaysCardsAreTheDueCardsReviewedTodayAndTheNewCardsIntroducedToday(t *testing.T) {
	deck := testDeck(40)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1, "k3")

	_, progress = meetNewCardsOn(t, deck, progress, march(2))

	want := sorted(append([]string{"k3"}, deckKeys(deck[testRation:2*testRation])...))
	if got := sorted(deckKeys(TodaysCards(deck, progress, march(2)))); !slices.Equal(got, want) {
		t.Errorf("TodaysCards = %v, want the Due card reviewed and the Ration introduced: %v", got, want)
	}
}

func TestTodaysCardsLeaveOutCardsAnsweredOnOtherDaysCardsStillDueAndCardsNoLongerInTheDeck(t *testing.T) {
	deck := testDeck(5)
	today := march(2)
	progress := Progress{
		identity("k0"):   {Box: 2, Due: march(4), Introduced: march(1)},
		identity("k1"):   {Box: 1, Due: march(2), Introduced: march(1)},
		identity("k2"):   {Box: 3, Due: march(5), Introduced: march(1)},
		identity("k3"):   {Box: HighestBox, Due: march(18), Introduced: march(1)},
		identity("gone"): {Box: 1, Due: march(3), Introduced: march(1)},
	}

	got := deckKeys(TodaysCards(deck, progress, today))

	if want := []string{"k0", "k3"}; !slices.Equal(got, want) {
		t.Errorf("TodaysCards = %v, want only the cards answered today, in Deck order: %v", got, want)
	}
}

func TestAPracticeRoundOnADayWithNoNewCardsDealsTheDueCardsReviewedToday(t *testing.T) {
	deck := testDeck(40)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1)
	r := NewDailyReview(deck, progress, march(3), testRation, AnswerFlip, rand.NewPCG(1, 2))
	review(t, r, "k2", "k9")
	before := r.Progress()
	if introduced := r.TodaysKeys(); len(introduced) != 0 {
		t.Fatalf("no Ration was pulled, yet Today's keys lists %v", deckKeys(introduced))
	}

	dealt := practise(t, r.PracticeTodaysCards(), gotAll)

	if got, want := sorted(dealt), sorted(deckKeys(deck[:testRation])); !slices.Equal(got, want) {
		t.Errorf("practice dealt %v, want each Due card reviewed today once: %v", got, want)
	}
	if !maps.Equal(r.Progress(), before) {
		t.Errorf("a practice round over reviewed Due cards changed Progress")
	}
}

func TestALaterLaunchTheSameDayPractisesTheDueCardsReviewedEarlier(t *testing.T) {
	deck := testDeck(40)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1)
	_, progress = reviewOn(t, deck, progress, march(3), "k4")

	later := NewDailyReview(deck, progress, march(3), testRation, AnswerFlip, rand.NewPCG(5, 6))
	if !later.Done() {
		t.Fatalf("a later launch dealt %d cards again", later.Remaining())
	}
	dealt := practise(t, later.PracticeTodaysCards(), gotAll)

	if got, want := sorted(dealt), sorted(deckKeys(deck[:testRation])); !slices.Equal(got, want) {
		t.Errorf("a later launch practised %v, want %v", got, want)
	}
}

func TestTheNextDayNoLongerPractisesYesterdaysCards(t *testing.T) {
	deck := testDeck(40)
	_, progress := meetNewCardsOn(t, deck, Progress{}, day1)
	_, progress = reviewOn(t, deck, progress, march(3))

	nextDay := NewDailyReview(deck, progress, march(4), testRation, AnswerFlip, rand.NewPCG(1, 2))

	if cards := nextDay.TodaysCards(); len(cards) != 0 {
		t.Errorf("the next day still counts %v as today's cards", deckKeys(cards))
	}
}
