package core

import (
	"fmt"
	"sort"
)

// Scope filters deck to the cards carrying any of the given categories: a
// card qualifies if it carries at least one selected category (any-match).
// An empty categories list is the default scope, the whole deck, and is
// returned unchanged. Combining categories unions their cards without
// duplicates, in deck order.
//
// If the scope matches no cards (e.g. a typo'd category), Scope returns a
// descriptive error listing the categories actually present in deck, rather
// than an empty drill.
func Scope(deck Deck, categories []string) (Deck, error) {
	if len(categories) == 0 {
		return deck, nil
	}

	want := make(map[string]bool, len(categories))
	for _, c := range categories {
		want[c] = true
	}

	var scoped Deck
	for _, card := range deck {
		for _, c := range card.Categories {
			if want[c] {
				scoped = append(scoped, card)
				break
			}
		}
	}

	if len(scoped) == 0 {
		return nil, fmt.Errorf("no cards match category scope %v; available categories: %s",
			categories, formatCategories(Categories(deck)))
	}
	return scoped, nil
}

// Categories returns the distinct categories present in deck, sorted, as
// derived from the cards themselves (categories are free-form and have no
// registry).
func Categories(deck Deck) []string {
	seen := map[string]bool{}
	for _, card := range deck {
		for _, c := range card.Categories {
			seen[c] = true
		}
	}
	cats := make([]string, 0, len(seen))
	for c := range seen {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	return cats
}

func formatCategories(cats []string) string {
	if len(cats) == 0 {
		return "(none defined on any card)"
	}
	out := ""
	for i, c := range cats {
		if i > 0 {
			out += ", "
		}
		out += fmt.Sprintf("%q", c)
	}
	return out
}

// CategoryCounts is how many cards of deck carry each category; a card
// carrying several categories counts under each.
func CategoryCounts(deck Deck) map[string]int {
	counts := map[string]int{}
	for _, card := range deck {
		for _, c := range card.Categories {
			counts[c]++
		}
	}
	return counts
}
