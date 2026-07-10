package core

import (
	"reflect"
	"testing"
)

func refDeck() Deck {
	return Deck{
		{Mode: ModeNormal, Description: "word forward", Keys: "w", Categories: []string{"motions"}},
		{Mode: ModeVisual, Description: "select inner word", Keys: "iw", Categories: []string{"text objects", "visual"}},
		{Mode: ModeNormal, Description: "delete line", Keys: "dd", Categories: []string{"editing"}},
		{Mode: ModeNormal, Description: "back word", Keys: "b", Categories: []string{"motions"}},
	}
}

func catNames(sections []ReferenceCategory) []string {
	names := make([]string, len(sections))
	for i, s := range sections {
		names[i] = s.Category
	}
	return names
}

func TestReferenceGroupsCardsByCategoryInSortedOrder(t *testing.T) {
	sections := Reference(refDeck(), nil)
	if got, want := catNames(sections), []string{"editing", "motions", "text objects", "visual"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("category order = %v, want %v", got, want)
	}
	// motions carries two cards, in deck order.
	var motions ReferenceCategory
	for _, s := range sections {
		if s.Category == "motions" {
			motions = s
		}
	}
	if keys := cardKeys(motions.Cards); !reflect.DeepEqual(keys, []string{"w", "b"}) {
		t.Errorf("motions cards = %v, want [w b] in deck order", keys)
	}
}

func TestReferenceNilScopeCoversWholeDeck(t *testing.T) {
	sections := Reference(refDeck(), nil)
	if got, want := catNames(sections), []string{"editing", "motions", "text objects", "visual"}; !reflect.DeepEqual(got, want) {
		t.Errorf("nil scope categories = %v, want whole deck %v", got, want)
	}
}

func TestReferenceScopeFiltersToSelectedCategories(t *testing.T) {
	sections := Reference(refDeck(), []string{"editing"})
	if got, want := catNames(sections), []string{"editing"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("scoped categories = %v, want %v", got, want)
	}
	if keys := cardKeys(sections[0].Cards); !reflect.DeepEqual(keys, []string{"dd"}) {
		t.Errorf("editing cards = %v, want [dd]", keys)
	}
}

func TestReferenceScopeIsSortedRegardlessOfInputOrder(t *testing.T) {
	sections := Reference(refDeck(), []string{"motions", "editing"})
	if got, want := catNames(sections), []string{"editing", "motions"}; !reflect.DeepEqual(got, want) {
		t.Errorf("scoped order = %v, want sorted %v", got, want)
	}
}

func TestReferenceDuplicatesMultiCategoryCardUnderEachCategory(t *testing.T) {
	// The "iw" card carries both "text objects" and "visual"; with both in
	// scope it must appear under each section.
	sections := Reference(refDeck(), []string{"text objects", "visual"})
	found := map[string]bool{}
	for _, s := range sections {
		for _, c := range s.Cards {
			if c.Keys == "iw" {
				found[s.Category] = true
			}
		}
	}
	if !found["text objects"] || !found["visual"] {
		t.Errorf("multi-category card should appear under both sections, got %v", found)
	}
}

func TestReferenceOmitsCategoriesWithNoInScopeCards(t *testing.T) {
	// "nonexistent" has no cards; it should not produce an empty section.
	sections := Reference(refDeck(), []string{"editing", "nonexistent"})
	if got, want := catNames(sections), []string{"editing"}; !reflect.DeepEqual(got, want) {
		t.Errorf("categories = %v, want %v (empty category omitted)", got, want)
	}
}

func cardKeys(cards Deck) []string {
	keys := make([]string, len(cards))
	for i, c := range cards {
		keys[i] = c.Keys
	}
	return keys
}
