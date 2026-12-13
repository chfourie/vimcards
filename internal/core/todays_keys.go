package core

// TodaysKeys lists the cards of deck whose Progress says they were introduced
// today, in introduction order. It needs nothing but the Deck and Progress, so
// it is the same on any launch during the day.
func TodaysKeys(deck Deck, progress Progress, today Date) Deck {
	beforeToday := Progress{}
	for id, card := range progress {
		if card.Introduced != today {
			beforeToday[id] = card
		}
	}
	var keys Deck
	for _, card := range newCardsToIntroduce(deck, beforeToday, len(deck)) {
		if p, reviewed := progress[card.Identity()]; reviewed && p.Introduced == today {
			keys = append(keys, card)
		}
	}
	return keys
}
