package core

import "sort"

// ReferenceCategory is one section of a Reference: a category and the in-scope
// cards carrying it, in deck order.
type ReferenceCategory struct {
	Category string
	Cards    Deck
}

// Reference builds the read-only reference view of deck restricted to scope:
// the in-scope cards grouped by category, categories in sorted order, each
// card appearing under every scoped category it carries. A nil or empty scope
// covers the whole deck (every category present). Categories with no in-scope
// cards are omitted. Reference is a pure projection — it never mutates deck.
func Reference(deck Deck, scope []string) []ReferenceCategory {
	var cats []string
	if len(scope) == 0 {
		cats = Categories(deck)
	} else {
		seen := make(map[string]bool, len(scope))
		for _, c := range scope {
			seen[c] = true
		}
		cats = make([]string, 0, len(seen))
		for c := range seen {
			cats = append(cats, c)
		}
		sort.Strings(cats)
	}

	sections := make([]ReferenceCategory, 0, len(cats))
	for _, cat := range cats {
		var cards Deck
		for _, card := range deck {
			for _, c := range card.Categories {
				if c == cat {
					cards = append(cards, card)
					break
				}
			}
		}
		if len(cards) > 0 {
			sections = append(sections, ReferenceCategory{Category: cat, Cards: cards})
		}
	}
	return sections
}
