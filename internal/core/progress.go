package core

import "maps"

const (
	LowestBox  = 1
	HighestBox = 5
)

var boxWaitDays = [HighestBox + 1]int{1: 1, 2: 2, 3: 4, 4: 8, 5: 16}

// CardProgress is what the tool remembers about one reviewed card.
type CardProgress struct {
	Box        int
	Due        Date
	Introduced Date
}

func (p CardProgress) isDue(today Date) bool { return !today.Before(p.Due) }

// Progress holds the CardProgress of every card ever reviewed in a Daily
// Review, including cards no longer in the Deck. A card with no entry is New.
type Progress map[Identity]CardProgress

func (p Progress) clone() Progress {
	if p == nil {
		return Progress{}
	}
	return maps.Clone(p)
}

// rationLeft is how many New cards are still to be introduced today: the
// Ration less the cards of deck introduced today. Progress for cards no
// longer in the Deck uses none of it.
func rationLeft(deck Deck, progress Progress, today Date, ration int) int {
	introduced := 0
	for _, card := range deck {
		if p, reviewed := progress[card.Identity()]; reviewed && p.Introduced == today {
			introduced++
		}
	}
	return max(0, ration-introduced)
}

// graded applies a card's first answer of the day: got it moves the card up
// one Box, missed it returns it to the lowest. A New card (reviewed false)
// counts as coming from the lowest Box and is introduced today.
func graded(before CardProgress, reviewed, gotIt bool, today Date) CardProgress {
	after := before
	if !reviewed {
		after = CardProgress{Box: LowestBox, Introduced: today}
	}
	if gotIt {
		after.Box = min(after.Box+1, HighestBox)
	} else {
		after.Box = LowestBox
	}
	after.Due = today.AddDays(boxWaitDays[after.Box])
	return after
}
