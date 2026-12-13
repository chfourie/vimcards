package core

import (
	"cmp"
	"fmt"
	"slices"
)

// ComparePacks orders Packs the way the Deck is assembled: by layer, lowest
// first, then by name.
func ComparePacks(a, b Pack) int {
	return cmp.Or(cmp.Compare(a.Layer, b.Layer), cmp.Compare(a.Name, b.Name))
}

// Assemble builds the Deck from the enabled Packs: Packs in layer order then
// by name, each Pack's cards in file order, every card attributed to its
// Pack. A card replaces any lower-layer card with the same Identity, and a
// hide removes one; a hide that matches no lower-layer card does nothing.
// Two cards with the same Identity in one layer are an error.
func Assemble(packs []Pack) (Deck, error) {
	ordered := slices.SortedFunc(slices.Values(packs), ComparePacks)
	if err := sameLayerClash(ordered); err != nil {
		return nil, err
	}

	highestClaim := map[Identity]Layer{}
	for _, p := range ordered {
		for _, c := range p.Cards {
			highestClaim[c.Identity()] = p.Layer
		}
		for _, h := range p.Hides {
			highestClaim[h] = p.Layer
		}
	}

	var deck Deck
	for _, p := range ordered {
		for _, c := range p.Cards {
			if highestClaim[c.Identity()] > p.Layer {
				continue
			}
			c.Pack = p.Name
			deck = append(deck, c)
		}
	}
	if len(deck) == 0 {
		return nil, fmt.Errorf("the Deck has no cards")
	}
	return deck, nil
}

func sameLayerClash(ordered []Pack) error {
	type layerIdentity struct {
		layer Layer
		id    Identity
	}
	definedBy := map[layerIdentity]string{}
	for _, p := range ordered {
		for _, c := range p.Cards {
			key := layerIdentity{p.Layer, c.Identity()}
			first, clash := definedBy[key]
			switch {
			case !clash:
				definedBy[key] = p.Name
			case first == p.Name:
				return fmt.Errorf("%s %q is defined twice in Pack %q", c.Mode, c.Keys, p.Name)
			default:
				return fmt.Errorf("%s %q is defined by both Pack %q and Pack %q, which share the %s layer",
					c.Mode, c.Keys, first, p.Name, p.Layer)
			}
		}
	}
	return nil
}
