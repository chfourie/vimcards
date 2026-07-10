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

// Drive a full run through the public API exactly as a frontend would:
// current card -> flip -> advance, until the run ends.
func drainRun(t *testing.T, run *DeckRun) []Card {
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
		run.Advance()
		if len(seen) > 10_000 {
			t.Fatal("run never ended")
		}
	}
	return seen
}

func TestDeckRunDealsEveryCardExactlyOnceThenEnds(t *testing.T) {
	deck := testDeck(15)
	run := NewDeckRun(deck, rand.NewPCG(1, 2))

	seen := drainRun(t, run)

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
		return drainRun(t, NewDeckRun(deck, rand.NewPCG(seed, seed)))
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

func TestDeckRunAdvanceResetsFlip(t *testing.T) {
	run := NewDeckRun(testDeck(3), rand.NewPCG(7, 7))
	run.Flip()
	run.Advance()
	if run.Flipped() {
		t.Error("Advance() must present the next card on its description side")
	}
}

func TestDeckRunProgress(t *testing.T) {
	run := NewDeckRun(testDeck(3), rand.NewPCG(7, 7))
	pos, total := run.Progress()
	if pos != 1 || total != 3 {
		t.Errorf("Progress() = %d/%d, want 1/3", pos, total)
	}
	run.Flip()
	run.Advance()
	if pos, _ = run.Progress(); pos != 2 {
		t.Errorf("Progress() pos = %d after one advance, want 2", pos)
	}
}

func TestDeckRunSingleCard(t *testing.T) {
	run := NewDeckRun(testDeck(1), rand.NewPCG(3, 3))
	seen := drainRun(t, run)
	if len(seen) != 1 || !run.Done() {
		t.Errorf("single-card run: saw %d cards, done=%v", len(seen), run.Done())
	}
}
