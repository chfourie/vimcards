package core

import (
	"math/rand/v2"
	"testing"
)

// drawEndless drives n deals through the public API exactly as a frontend
// would: current card -> flip -> advance, recording the card dealt and the
// side it was dealt on before each flip.
func drawEndless(t *testing.T, run *EndlessRun, n int) (cards []Card, sides []Side) {
	t.Helper()
	for i := 0; i < n; i++ {
		card := run.Current()
		if run.Flipped() {
			t.Fatal("card should present its first side before Flip()")
		}
		if got := run.VisibleSide(); got != run.CurrentSide() {
			t.Fatalf("VisibleSide() before Flip() = %v, want CurrentSide() %v", got, run.CurrentSide())
		}
		cards = append(cards, card)
		sides = append(sides, run.CurrentSide())

		run.Flip()
		if !run.Flipped() {
			t.Fatal("Flip() did not flip the card")
		}
		if want := run.CurrentSide().other(); run.VisibleSide() != want {
			t.Fatalf("VisibleSide() after Flip() = %v, want %v", run.VisibleSide(), want)
		}

		run.Advance()
	}
	return cards, sides
}

func TestEndlessRunNeverRepeatsConsecutively(t *testing.T) {
	run := NewEndlessRun(testDeck(5), rand.NewPCG(1, 1), FirstSideDescription, AnswerFlip)
	cards, _ := drawEndless(t, run, 500)

	for i := 1; i < len(cards); i++ {
		if cards[i].Keys == cards[i-1].Keys {
			t.Fatalf("card %q dealt twice consecutively at position %d", cards[i].Keys, i)
		}
	}
}

func TestEndlessRunRepeatsDoOccur(t *testing.T) {
	run := NewEndlessRun(testDeck(3), rand.NewPCG(1, 1), FirstSideDescription, AnswerFlip)
	cards, _ := drawEndless(t, run, 200)

	counts := map[string]int{}
	for _, c := range cards {
		counts[c.Keys]++
	}
	repeated := false
	for _, n := range counts {
		if n > 1 {
			repeated = true
			break
		}
	}
	if !repeated {
		t.Error("expected some card to be dealt more than once over many draws; endless mode should allow repeats")
	}
}

func TestEndlessRunSingleCardScopeDealsItRepeatedly(t *testing.T) {
	deck := testDeck(1)
	run := NewEndlessRun(deck, rand.NewPCG(1, 1), FirstSideDescription, AnswerFlip)
	cards, _ := drawEndless(t, run, 20)

	for i, c := range cards {
		if c.Keys != deck[0].Keys {
			t.Fatalf("deal %d dealt %q, want the only in-scope card %q", i, c.Keys, deck[0].Keys)
		}
	}
}

func TestEndlessRunFirstSideDescriptionIsUniform(t *testing.T) {
	run := NewEndlessRun(testDeck(5), rand.NewPCG(1, 1), FirstSideDescription, AnswerFlip)
	_, sides := drawEndless(t, run, 20)
	for _, side := range sides {
		if side != SideDescription {
			t.Fatalf("first side = %v, want %v for FirstSideDescription", side, SideDescription)
		}
	}
}

func TestEndlessRunFirstSideKeysIsUniform(t *testing.T) {
	run := NewEndlessRun(testDeck(5), rand.NewPCG(1, 1), FirstSideKeys, AnswerFlip)
	_, sides := drawEndless(t, run, 20)
	for _, side := range sides {
		if side != SideKeys {
			t.Fatalf("first side = %v, want %v for FirstSideKeys", side, SideKeys)
		}
	}
}

// TestEndlessRunFirstSideRandomVariesPerDeal verifies random first side is
// decided independently on every deal, not just once per card.
func TestEndlessRunFirstSideRandomVariesPerDeal(t *testing.T) {
	run := NewEndlessRun(testDeck(5), rand.NewPCG(1, 1), FirstSideRandom, AnswerFlip)
	_, sides := drawEndless(t, run, 60)

	sawDescription, sawKeys := false, false
	for _, side := range sides {
		switch side {
		case SideDescription:
			sawDescription = true
		case SideKeys:
			sawKeys = true
		}
	}
	if !sawDescription || !sawKeys {
		t.Fatalf("random first side did not vary: sawDescription=%v sawKeys=%v", sawDescription, sawKeys)
	}
}

// TestEndlessRunFirstSideRandomVariesForRepeatedSingleCard verifies a
// single-card scope still gets a fresh random side on each of its repeated
// deals, mirroring DeckRun's re-queue behaviour.
func TestEndlessRunFirstSideRandomVariesForRepeatedSingleCard(t *testing.T) {
	run := NewEndlessRun(testDeck(1), rand.NewPCG(1, 1), FirstSideRandom, AnswerFlip)
	_, sides := drawEndless(t, run, 40)

	sawDescription, sawKeys := false, false
	for _, side := range sides {
		switch side {
		case SideDescription:
			sawDescription = true
		case SideKeys:
			sawKeys = true
		}
	}
	if !sawDescription || !sawKeys {
		t.Fatalf("single repeated card should get a fresh random side per deal, got sides: %v", sides)
	}
}

func TestEveryDrillButEndlessModeSelfGrades(t *testing.T) {
	deck := testDeck(3)
	run := NewDeckRun(deck, rand.NewPCG(1, 2), FirstSideDescription, AnswerType)
	review := NewDailyReview(deck, Progress{}, NewDate(2026, 3, 1), testRation, AnswerType, rand.NewPCG(1, 2))
	review.PullNextRation()
	endless := NewEndlessRun(deck, rand.NewPCG(1, 2), FirstSideDescription, AnswerType)

	if !run.SelfGrades() || !review.SelfGrades() || !review.PracticeTodaysKeys().SelfGrades() {
		t.Error("a Deck Run, a Daily Review and a practice round Self-grade the cards that are flipped")
	}
	if endless.SelfGrades() {
		t.Error("Endless Mode has no grading")
	}
}
