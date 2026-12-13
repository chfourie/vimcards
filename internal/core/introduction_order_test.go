package core

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// tieredCards builds count cards for a Pack, keyed "<prefix>1".."<prefix>N" in
// file order, all in tier.
func tieredCards(prefix string, tier Tier, count int) []Card {
	cards := make([]Card, count)
	for i := range cards {
		keys := fmt.Sprintf("%s%d", prefix, i+1)
		cards[i] = Card{Mode: ModeNormal, Description: "do " + keys, Keys: keys, Tier: tier}
	}
	return cards
}

func pack(name string, layer Layer, cards ...[]Card) Pack {
	return Pack{Name: name, Layer: layer, Cards: slices.Concat(cards...)}
}

func assembled(t *testing.T, packs ...Pack) Deck {
	t.Helper()
	deck, err := Assemble(packs)
	if err != nil {
		t.Fatal(err)
	}
	return deck
}

// newCardsDealt returns the keys of the New cards one pull of the given
// ration deals on day1, in the order they are dealt.
func newCardsDealt(t *testing.T, deck Deck, progress Progress, ration int) []string {
	t.Helper()
	r := NewDailyReview(deck, progress, day1, ration, AnswerFlip, rand.NewPCG(1, 2))
	review(t, r)
	r.PullNextRation()
	var keys []string
	for _, a := range review(t, r) {
		if a.isNew {
			keys = append(keys, a.keys)
		}
	}
	return keys
}

func assertKeys(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("New cards dealt:\n got %v\nwant %v", got, want)
	}
}

func TestNewCardsAreIntroducedEssentialThenUsefulThenRare(t *testing.T) {
	deck := assembled(t, pack("vim", LayerBase,
		tieredCards("r", TierRare, 2),
		tieredCards("u", TierUseful, 2),
		tieredCards("e", TierEssential, 2),
	))

	assertKeys(t, newCardsDealt(t, deck, Progress{}, 6), "e1", "e2", "u1", "u2", "r1", "r2")
}

func TestATiersSlotsAreSharedBetweenTwoPacksInProportionToTheirNewCards(t *testing.T) {
	deck := assembled(t,
		pack("vim", LayerBase, tieredCards("v", TierEssential, 6)),
		pack("lazyvim", LayerShipped, tieredCards("l", TierEssential, 3)),
	)

	assertKeys(t, newCardsDealt(t, deck, Progress{}, 6), "v1", "v2", "v3", "v4", "l1", "l2")
}

func TestThreePacksShareATierByLargestRemainder(t *testing.T) {
	deck := assembled(t,
		pack("vim", LayerBase, tieredCards("v", TierEssential, 5)),
		pack("lazyvim", LayerShipped, tieredCards("l", TierEssential, 3)),
		pack("mine", LayerOwn, tieredCards("m", TierEssential, 2)),
	)

	// Exact shares 2.0, 1.2 and 0.8: the one slot left after rounding down
	// goes to the largest remainder.
	assertKeys(t, newCardsDealt(t, deck, Progress{}, 4), "v1", "v2", "l1", "m1")
}

func TestTiedRemaindersGoToTheLowerLayer(t *testing.T) {
	deck := assembled(t,
		pack("zz-own", LayerOwn, tieredCards("o", TierEssential, 3)),
		pack("vim", LayerBase, tieredCards("v", TierEssential, 3)),
		pack("lazyvim", LayerShipped, tieredCards("l", TierEssential, 3)),
	)

	// Exact shares 1.33 each: both rounding slots go to the lowest layers.
	assertKeys(t, newCardsDealt(t, deck, Progress{}, 5), "v1", "v2", "l1", "l2", "o1")
}

func TestSlotsATierCannotFillSpillIntoTheNextTierByTheSameRule(t *testing.T) {
	deck := assembled(t,
		pack("vim", LayerBase, tieredCards("ve", TierEssential, 1), tieredCards("vu", TierUseful, 6), tieredCards("vr", TierRare, 2)),
		pack("lazyvim", LayerShipped, tieredCards("lr", TierRare, 2), tieredCards("le", TierEssential, 1), tieredCards("lu", TierUseful, 2)),
	)

	assertKeys(t, newCardsDealt(t, deck, Progress{}, 6),
		"ve1", "le1", "vu1", "vu2", "vu3", "lu1")
	assertKeys(t, newCardsDealt(t, deck, Progress{}, 12),
		"ve1", "le1", "vu1", "vu2", "vu3", "vu4", "vu5", "vu6", "lu1", "lu2", "vr1", "lr1")
}

func TestATierExhaustedMidRationIsFinishedBeforeTheNextTierStarts(t *testing.T) {
	deck := assembled(t,
		pack("vim", LayerBase, tieredCards("vu", TierUseful, 4), tieredCards("ve", TierEssential, 4)),
		pack("lazyvim", LayerShipped, tieredCards("le", TierEssential, 2), tieredCards("lu", TierUseful, 4)),
	)
	const ration = 4

	day1Review := NewDailyReview(deck, Progress{}, day1, ration, AnswerFlip, rand.NewPCG(1, 2))
	day1Review.PullNextRation()
	assertKeys(t, keysOf(review(t, day1Review)), "ve1", "ve2", "ve3", "le1")

	day2Review := NewDailyReview(deck, day1Review.Progress(), march(2), ration, AnswerFlip, rand.NewPCG(1, 2))
	day2Review.PullNextRation()
	assertKeys(t, keysOf(review(t, day2Review)), "ve4", "le2", "vu1", "lu1")
}

func TestTheSameDeckProgressAndDateAlwaysIntroduceTheSameCards(t *testing.T) {
	deck := assembled(t,
		pack("vim", LayerBase, tieredCards("v", TierEssential, 7), tieredCards("vu", TierUseful, 5)),
		pack("lazyvim", LayerShipped, tieredCards("l", TierEssential, 4)),
		pack("mine", LayerOwn, tieredCards("m", TierEssential, 3)),
	)
	progress := Progress{identity("v1"): {Box: 2, Due: march(5), Introduced: day1}}

	first := newCardsDealt(t, deck, progress, testRation)
	for range 20 {
		assertKeys(t, newCardsDealt(t, deck, progress, testRation), first...)
	}
}

func TestASinglePackWithoutTiersIsIntroducedInDeckOrder(t *testing.T) {
	cards := tieredCards("k", "", 20)
	deck := assembled(t, pack("vim", LayerBase, cards))

	want := make([]string, testRation)
	for i := range want {
		want[i] = fmt.Sprintf("k%d", i+1)
	}
	assertKeys(t, newCardsDealt(t, deck, Progress{}, testRation), want...)
}
