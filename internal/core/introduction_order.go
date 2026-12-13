package core

var introductionTiers = []Tier{TierEssential, TierUseful, TierRare}

// newCardsToIntroduce picks the next slots New cards of deck in introduction
// order. Tiers go essential, then useful, then rare, a Tier's leftover slots
// spilling into the next. Within a Tier the slots are shared between Packs in
// proportion to each Pack's New cards in that Tier (largest remainder, ties
// to the lower layer), and each Pack gives a run from the top of its file.
func newCardsToIntroduce(deck Deck, progress Progress, slots int) []Card {
	var chosen []Card
	for _, tier := range introductionTiers {
		slotsLeft := slots - len(chosen)
		if slotsLeft <= 0 {
			break
		}
		runs := newCardsByPack(deck, progress, tier)
		for i, share := range proportionalShares(runLengths(runs), slotsLeft) {
			chosen = append(chosen, runs[i][:share]...)
		}
	}
	return chosen
}

// newCardsByPack groups the New cards of one Tier by Pack, Packs in Deck
// (layer) order and each Pack's cards in Deck (file) order.
func newCardsByPack(deck Deck, progress Progress, tier Tier) [][]Card {
	var runs [][]Card
	runOfPack := map[string]int{}
	for _, card := range deck {
		if _, reviewed := progress[card.Identity()]; reviewed || effectiveTier(card) != tier {
			continue
		}
		i, seen := runOfPack[card.Pack]
		if !seen {
			i = len(runs)
			runOfPack[card.Pack] = i
			runs = append(runs, nil)
		}
		runs[i] = append(runs[i], card)
	}
	return runs
}

func runLengths(runs [][]Card) []int {
	lengths := make([]int, len(runs))
	for i, run := range runs {
		lengths[i] = len(run)
	}
	return lengths
}

// proportionalShares splits slots between groups in proportion to their
// sizes by largest-remainder rounding, ties going to the earlier group. When
// the groups hold no more than slots, every group is taken whole.
func proportionalShares(sizes []int, slots int) []int {
	total := 0
	for _, size := range sizes {
		total += size
	}
	shares := make([]int, len(sizes))
	if total <= slots {
		copy(shares, sizes)
		return shares
	}

	remainders := make([]int, len(sizes))
	handedOut := 0
	for i, size := range sizes {
		shares[i] = slots * size / total
		remainders[i] = slots * size % total
		handedOut += shares[i]
	}
	for ; handedOut < slots; handedOut++ {
		largest := 0
		for i := range remainders {
			if remainders[i] > remainders[largest] {
				largest = i
			}
		}
		shares[largest]++
		remainders[largest] = -1
	}
	return shares
}

func effectiveTier(card Card) Tier {
	if card.Tier == "" {
		return TierUseful
	}
	return card.Tier
}
