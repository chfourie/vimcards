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

// lastAnswered is the day of the answer that put the card in its Box: a card
// is always Due its Box's wait after that day.
func (p CardProgress) lastAnswered() Date { return p.Due.AddDays(-boxWaitDays[p.Box]) }

// Progress holds the CardProgress of every card ever reviewed in a Daily
// Review, including cards no longer in the Deck. A card with no entry is New.
type Progress map[Identity]CardProgress

func (p Progress) clone() Progress {
	if p == nil {
		return Progress{}
	}
	return maps.Clone(p)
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
