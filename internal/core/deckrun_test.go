package core

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func testDeck(n int) Deck {
	deck := make(Deck, n)
	for i := range deck {
		deck[i] = Card{
			Mode:        ModeNormal,
			Description: fmt.Sprintf("card %d", i),
			Keys:        fmt.Sprintf("k%d", i),
		}
	}
	return deck
}

// drainRun drives a full run through the public API exactly as a frontend
// would: current card -> flip -> grade, until the run ends. grade decides
// the self-grade for each dealt card (by key); cards not mentioned default
// to got-it.
func drainRun(t *testing.T, run *DeckRun, grade func(keys string) bool) []Card {
	t.Helper()
	var seen []Card
	for !run.Done() {
		card, ok := run.Current()
		if !ok {
			t.Fatal("Current() reported no card while run not done")
		}
		if run.Flipped() {
			t.Fatal("card should present description side first")
		}
		run.Flip()
		if !run.Flipped() {
			t.Fatal("Flip() did not flip the card")
		}
		seen = append(seen, card)
		gotIt := true
		if grade != nil {
			gotIt = grade(card.Keys)
		}
		run.Grade(gotIt)
		if len(seen) > 10_000 {
			t.Fatal("run never ended")
		}
	}
	return seen
}

func TestDeckRunDealsEveryCardExactlyOnceThenEnds(t *testing.T) {
	deck := testDeck(15)
	run := NewDeckRun(deck, rand.NewPCG(1, 2), FirstSideDescription, AnswerFlip)

	seen := drainRun(t, run, nil)

	if len(seen) != len(deck) {
		t.Fatalf("saw %d cards, want %d", len(seen), len(deck))
	}
	counts := map[string]int{}
	for _, c := range seen {
		counts[c.Keys]++
	}
	for _, c := range deck {
		if counts[c.Keys] != 1 {
			t.Errorf("card %q appeared %d times, want exactly 1", c.Keys, counts[c.Keys])
		}
	}
	if _, ok := run.Current(); ok {
		t.Error("Current() should report no card after the run is exhausted")
	}
}

func TestDeckRunShufflesViaInjectedSource(t *testing.T) {
	deck := testDeck(15)
	order := func(seed uint64) []Card {
		return drainRun(t, NewDeckRun(deck, rand.NewPCG(seed, seed), FirstSideDescription, AnswerFlip), nil)
	}

	a1, a2, b := order(1), order(1), order(42)

	for i := range a1 {
		if a1[i].Keys != a2[i].Keys {
			t.Fatal("same seed must produce the same order")
		}
	}
	same := true
	for i := range a1 {
		if a1[i].Keys != b[i].Keys {
			same = false
			break
		}
	}
	if same {
		t.Error("different seeds produced identical order; deck does not appear shuffled")
	}
}

func TestDeckRunGradeResetsFlip(t *testing.T) {
	run := NewDeckRun(testDeck(3), rand.NewPCG(7, 7), FirstSideDescription, AnswerFlip)
	run.Flip()
	run.Grade(true)
	if run.Flipped() {
		t.Error("Grade() must present the next card on its description side")
	}
}

func TestDeckRunGradeInertBeforeFlip(t *testing.T) {
	run := NewDeckRun(testDeck(3), rand.NewPCG(7, 7), FirstSideDescription, AnswerFlip)
	before, _ := run.Current()

	run.Grade(true)

	after, ok := run.Current()
	if !ok || after.Keys != before.Keys {
		t.Error("Grade() before Flip() must not advance or retire the card")
	}
	if pos, _ := run.Progress(); pos != 1 {
		t.Errorf("Progress() pos = %d after inert grade, want 1", pos)
	}
	if run.Requeued() != 0 {
		t.Errorf("Requeued() = %d after inert grade, want 0", run.Requeued())
	}
}

func TestDeckRunProgress(t *testing.T) {
	run := NewDeckRun(testDeck(3), rand.NewPCG(7, 7), FirstSideDescription, AnswerFlip)
	pos, total := run.Progress()
	if pos != 1 || total != 3 {
		t.Errorf("Progress() = %d/%d, want 1/3", pos, total)
	}
	run.Flip()
	run.Grade(true)
	if pos, _ = run.Progress(); pos != 2 {
		t.Errorf("Progress() pos = %d after one got-it grade, want 2", pos)
	}
}

func TestDeckRunSingleCard(t *testing.T) {
	run := NewDeckRun(testDeck(1), rand.NewPCG(3, 3), FirstSideDescription, AnswerFlip)
	seen := drainRun(t, run, nil)
	if len(seen) != 1 || !run.Done() {
		t.Errorf("single-card run: saw %d cards, done=%v", len(seen), run.Done())
	}
}

// TestDeckRunMissedCardReappearsAfterInitialPass verifies that a card
// missed on its first deal comes back once the rest of the initial pass has
// been dealt, and the run only ends once it too has been got.
func TestDeckRunMissedCardReappearsAfterInitialPass(t *testing.T) {
	deck := testDeck(5)
	run := NewDeckRun(deck, rand.NewPCG(9, 9), FirstSideDescription, AnswerFlip)

	firstCard, _ := run.Current()
	missedKeys := firstCard.Keys

	var order []string
	missCount := 0
	seen := drainRun(t, run, func(keys string) bool {
		if keys == missedKeys && missCount == 0 {
			missCount++
			order = append(order, keys)
			return false
		}
		order = append(order, keys)
		return true
	})

	if !run.Done() {
		t.Fatal("run did not end after all cards got")
	}
	if len(seen) != len(deck)+1 {
		t.Fatalf("saw %d deals, want %d (deck + one re-queue)", len(seen), len(deck)+1)
	}
	if order[0] != missedKeys {
		t.Fatalf("expected missed card dealt first, got %q", order[0])
	}
	if order[len(order)-1] != missedKeys {
		t.Fatalf("expected missed card to reappear last, got %q", order[len(order)-1])
	}
	// It must not reappear until the rest of the initial pass has been dealt.
	for i := 1; i < len(deck); i++ {
		if order[i] == missedKeys {
			t.Fatalf("missed card reappeared at position %d, before the initial pass finished", i)
		}
	}
}

// TestDeckRunEndsOnlyWhenAllCardsGotOnce verifies Done() stays false while
// any card, including re-queued misses, has not yet been graded got-it.
func TestDeckRunEndsOnlyWhenAllCardsGotOnce(t *testing.T) {
	deck := testDeck(4)
	run := NewDeckRun(deck, rand.NewPCG(2, 2), FirstSideDescription, AnswerFlip)

	missed := map[string]bool{}
	firstFour := 0
	drainRun(t, run, func(keys string) bool {
		if firstFour < len(deck) && !missed[keys] {
			firstFour++
			missed[keys] = true
			return false // miss every card once on its first deal
		}
		return true
	})

	if !run.Done() {
		t.Fatal("run should be done once every card has been got once")
	}
	if run.Requeued() != len(deck) {
		t.Errorf("Requeued() = %d, want %d (every card missed once)", run.Requeued(), len(deck))
	}
}

// TestDeckRunRepeatedlyMissedCardKeepsReturning verifies a card missed
// several times in a row keeps getting re-queued until finally got.
func TestDeckRunRepeatedlyMissedCardKeepsReturning(t *testing.T) {
	deck := testDeck(3)
	run := NewDeckRun(deck, rand.NewPCG(11, 11), FirstSideDescription, AnswerFlip)

	target, _ := run.Current()
	misses := 0
	const wantMisses = 3

	deals := drainRun(t, run, func(keys string) bool {
		if keys == target.Keys && misses < wantMisses {
			misses++
			return false
		}
		return true
	})

	if misses != wantMisses {
		t.Fatalf("target card was missed %d times, want %d", misses, wantMisses)
	}
	targetDeals := 0
	for _, c := range deals {
		if c.Keys == target.Keys {
			targetDeals++
		}
	}
	if targetDeals != wantMisses+1 {
		t.Errorf("target card dealt %d times, want %d (misses + final got-it)", targetDeals, wantMisses+1)
	}
	if run.Requeued() != wantMisses {
		t.Errorf("Requeued() = %d, want %d", run.Requeued(), wantMisses)
	}
	if !run.Done() {
		t.Error("run should be done once the repeatedly missed card is finally got")
	}
}

func TestDeckRunRemainingAndRequeuedCounters(t *testing.T) {
	deck := testDeck(3)
	run := NewDeckRun(deck, rand.NewPCG(5, 5), FirstSideDescription, AnswerFlip)

	if r := run.Remaining(); r != 3 {
		t.Fatalf("Remaining() = %d, want 3", r)
	}
	if r := run.Requeued(); r != 0 {
		t.Fatalf("Requeued() = %d, want 0", r)
	}

	run.Flip()
	run.Grade(false) // miss: card goes to the back, remaining count unchanged

	if r := run.Remaining(); r != 3 {
		t.Errorf("Remaining() = %d after a miss, want 3 (card re-queued, not lost)", r)
	}
	if r := run.Requeued(); r != 1 {
		t.Errorf("Requeued() = %d after one miss, want 1", r)
	}

	run.Flip()
	run.Grade(true) // got it: remaining drops

	if r := run.Remaining(); r != 2 {
		t.Errorf("Remaining() = %d after a got-it grade, want 2", r)
	}
}

// dealtSides drains a run, recording the side shown for each card before it
// is flipped (CurrentSide/VisibleSide agree pre-flip), and always misses so
// every card in a small deck reappears, giving repeated presentations.
func dealtSides(t *testing.T, run *DeckRun, deals int) []Side {
	t.Helper()
	var sides []Side
	for i := 0; i < deals; i++ {
		if run.Done() {
			t.Fatalf("run finished after %d deals, want at least %d", i, deals)
		}
		if got := run.VisibleSide(); got != run.CurrentSide() {
			t.Fatalf("VisibleSide() before Flip() = %v, want CurrentSide() %v", got, run.CurrentSide())
		}
		sides = append(sides, run.CurrentSide())
		run.Flip()
		if want := run.CurrentSide().other(); run.VisibleSide() != want {
			t.Fatalf("VisibleSide() after Flip() = %v, want %v", run.VisibleSide(), want)
		}
		run.Grade(false) // miss, so the card keeps reappearing
	}
	return sides
}

func TestDeckRunFirstSideDescriptionIsUniform(t *testing.T) {
	run := NewDeckRun(testDeck(5), rand.NewPCG(1, 1), FirstSideDescription, AnswerFlip)
	for _, side := range dealtSides(t, run, 12) {
		if side != SideDescription {
			t.Fatalf("first side = %v, want %v for FirstSideDescription", side, SideDescription)
		}
	}
}

func TestDeckRunFirstSideKeysIsUniform(t *testing.T) {
	run := NewDeckRun(testDeck(5), rand.NewPCG(1, 1), FirstSideKeys, AnswerFlip)
	for _, side := range dealtSides(t, run, 12) {
		if side != SideKeys {
			t.Fatalf("first side = %v, want %v for FirstSideKeys", side, SideKeys)
		}
	}
}

// TestDeckRunFirstSideRandomVariesWithinARun verifies random first side is
// decided per card: a single run contains both directions.
func TestDeckRunFirstSideRandomVariesWithinARun(t *testing.T) {
	run := NewDeckRun(testDeck(10), rand.NewPCG(1, 1), FirstSideRandom, AnswerFlip)

	sawDescription, sawKeys := false, false
	for i := 0; i < 30 && !run.Done(); i++ {
		switch run.CurrentSide() {
		case SideDescription:
			sawDescription = true
		case SideKeys:
			sawKeys = true
		}
		run.Flip()
		run.Grade(true)
	}

	if !sawDescription || !sawKeys {
		t.Fatalf("random first side did not vary: sawDescription=%v sawKeys=%v", sawDescription, sawKeys)
	}
}

// TestDeckRunFirstSideRandomIsNotStickyAcrossRequeue verifies a re-queued
// card is not stuck on the side it showed before: random is redrawn every
// presentation, including on reappearance after a miss.
func TestDeckRunFirstSideRandomIsNotStickyAcrossRequeue(t *testing.T) {
	run := NewDeckRun(testDeck(1), rand.NewPCG(1, 1), FirstSideRandom, AnswerFlip)

	sides := dealtSides(t, run, 30)

	sawDescription, sawKeys := false, false
	for _, side := range sides {
		if side == SideDescription {
			sawDescription = true
		} else {
			sawKeys = true
		}
	}
	if !sawDescription || !sawKeys {
		t.Fatalf("single re-queued card should get a fresh random side per presentation, got sides: %v", sides)
	}
}

func TestParseFirstSide(t *testing.T) {
	for _, s := range []string{"description", "keys", "random"} {
		if got, err := ParseFirstSide(s); err != nil || got != FirstSide(s) {
			t.Errorf("ParseFirstSide(%q) = %v, %v; want %v, nil", s, got, err, s)
		}
	}
	if _, err := ParseFirstSide("bogus"); err == nil {
		t.Error("ParseFirstSide(\"bogus\") should error")
	}
}
