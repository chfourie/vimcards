package core

import "maps"

// CardID identifies a card by its mode and canonical key combination
// (ADR-0003). Description, alternates and categories are not part of it.
type CardID struct {
	Mode Mode
	Keys string
}

func (c Card) ID() CardID { return CardID{Mode: c.Mode, Keys: c.Keys} }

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
type Progress map[CardID]CardProgress

func (p Progress) clone() Progress {
	if p == nil {
		return Progress{}
	}
	return maps.Clone(p)
}

func (p Progress) introducedOn(day Date) int {
	count := 0
	for _, card := range p {
		if card.Introduced == day {
			count++
		}
	}
	return count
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
