package core

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func categorizedDeck() Deck {
	return Deck{
		{Mode: ModeNormal, Description: "d0", Keys: "k0", Categories: []string{"motions"}},
		{Mode: ModeNormal, Description: "d1", Keys: "k1", Categories: []string{"windows/panes"}},
		{Mode: ModeVisual, Description: "d2", Keys: "k2", Categories: []string{"visual mode", "windows/panes"}},
		{Mode: ModeNormal, Description: "d3", Keys: "k3", Categories: []string{"marks"}},
	}
}

func TestScopeEmptyCategoriesReturnsWholeDeck(t *testing.T) {
	deck := categorizedDeck()
	scoped, err := Scope(deck, nil)
	if err != nil {
		t.Fatalf("Scope(nil) returned error: %v", err)
	}
	if len(scoped) != len(deck) {
		t.Fatalf("Scope(nil) = %d cards, want %d (whole deck)", len(scoped), len(deck))
	}
}

func TestScopeSingleCategoryRestrictsDeck(t *testing.T) {
	deck := categorizedDeck()
	scoped, err := Scope(deck, []string{"windows/panes"})
	if err != nil {
		t.Fatalf("Scope returned error: %v", err)
	}
	if len(scoped) != 2 {
		t.Fatalf("Scope(\"windows/panes\") = %d cards, want 2", len(scoped))
	}
	for _, c := range scoped {
		if c.Keys != "k1" && c.Keys != "k2" {
			t.Errorf("unexpected card %q in scope", c.Keys)
		}
	}
}

// TestScopeAnyMatchQualifiesMultiCategoryCard verifies a card carrying
// several categories qualifies via any one selected category.
func TestScopeAnyMatchQualifiesMultiCategoryCard(t *testing.T) {
	deck := categorizedDeck()
	scoped, err := Scope(deck, []string{"visual mode"})
	if err != nil {
		t.Fatalf("Scope returned error: %v", err)
	}
	if len(scoped) != 1 || scoped[0].Keys != "k2" {
		t.Fatalf("Scope(\"visual mode\") = %v, want just k2 (multi-category card)", scoped)
	}
}

// TestScopeCombiningCategoriesUnionsWithoutDuplicates verifies that
// combining categories unions their cards, and a card matching more than one
// selected category appears only once.
func TestScopeCombiningCategoriesUnionsWithoutDuplicates(t *testing.T) {
	deck := categorizedDeck()
	scoped, err := Scope(deck, []string{"motions", "visual mode", "windows/panes"})
	if err != nil {
		t.Fatalf("Scope returned error: %v", err)
	}
	if len(scoped) != 3 {
		t.Fatalf("Scope union = %d cards, want 3 (k0, k1, k2 with k2 counted once)", len(scoped))
	}
	counts := map[string]int{}
	for _, c := range scoped {
		counts[c.Keys]++
	}
	for _, k := range []string{"k0", "k1", "k2"} {
		if counts[k] != 1 {
			t.Errorf("card %q appeared %d times in union, want exactly 1", k, counts[k])
		}
	}
	if counts["k3"] != 0 {
		t.Errorf("card %q should not be in scope", "k3")
	}
}

// TestScopeUnknownCategoryErrorsWithAvailableCategories verifies a typo'd or
// unknown category produces a descriptive error listing the categories that
// do exist, rather than an empty drill.
func TestScopeUnknownCategoryErrorsWithAvailableCategories(t *testing.T) {
	deck := categorizedDeck()
	_, err := Scope(deck, []string{"vizual mode"})
	if err == nil {
		t.Fatal("expected error for unmatched category, got nil")
	}
	for _, want := range []string{"motions", "marks", "visual mode", "windows/panes"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should list available category %q, got: %v", want, err)
		}
	}
}

func TestScopeMultipleUnknownCategoriesErrors(t *testing.T) {
	deck := categorizedDeck()
	_, err := Scope(deck, []string{"nope", "also-nope"})
	if err == nil {
		t.Fatal("expected error when no category in scope matches, got nil")
	}
}

func TestCategoriesDerivesFromDeck(t *testing.T) {
	cats := Categories(categorizedDeck())
	want := []string{"marks", "motions", "visual mode", "windows/panes"}
	if len(cats) != len(want) {
		t.Fatalf("Categories() = %v, want %v", cats, want)
	}
	for i, c := range want {
		if cats[i] != c {
			t.Errorf("Categories()[%d] = %q, want %q", i, cats[i], c)
		}
	}
}

func TestCategoriesEmptyDeckWithNoCategories(t *testing.T) {
	deck := testDeck(3) // helper cards have no categories set
	if cats := Categories(deck); len(cats) != 0 {
		t.Errorf("Categories() = %v, want empty", cats)
	}
}

// TestScopeWorksWithDeckRun verifies a scoped Deck feeds a Deck Run exactly
// as an unscoped one does: every card in the scoped deck appears once.
func TestScopeWorksWithDeckRun(t *testing.T) {
	deck := categorizedDeck()
	scoped, err := Scope(deck, []string{"windows/panes"})
	if err != nil {
		t.Fatalf("Scope returned error: %v", err)
	}
	run := NewDeckRun(scoped, rand.NewPCG(1, 2), FirstSideDescription, AnswerFlip)
	seen := drainRun(t, run, nil)
	if len(seen) != len(scoped) {
		t.Fatalf("scoped Deck Run saw %d cards, want %d", len(seen), len(scoped))
	}
}

// TestScopeWorksWithEndlessRun verifies a scoped Deck feeds an Endless Run
// exactly as an unscoped one does: draws stay within the scoped cards.
func TestScopeWorksWithEndlessRun(t *testing.T) {
	deck := categorizedDeck()
	scoped, err := Scope(deck, []string{"windows/panes"})
	if err != nil {
		t.Fatalf("Scope returned error: %v", err)
	}
	inScope := map[string]bool{}
	for _, c := range scoped {
		inScope[c.Keys] = true
	}

	run := NewEndlessRun(scoped, rand.NewPCG(1, 2), FirstSideDescription, AnswerFlip)
	for i := 0; i < 10; i++ {
		if !inScope[run.Current().Keys] {
			t.Fatalf("Endless Run dealt out-of-scope card %q", run.Current().Keys)
		}
		run.Flip()
		run.Advance()
	}
}

func TestCategoryCountsCountsEachCardUnderEveryCategoryItCarries(t *testing.T) {
	got := CategoryCounts(categorizedDeck())

	want := map[string]int{"motions": 1, "windows/panes": 2, "visual mode": 1, "marks": 1}
	if len(got) != len(want) {
		t.Fatalf("CategoryCounts = %v, want %v", got, want)
	}
	for c, n := range want {
		if got[c] != n {
			t.Errorf("CategoryCounts[%q] = %d, want %d", c, got[c], n)
		}
	}
}
