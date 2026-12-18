package core

// TodaysCards lists the cards of deck answered in today's Daily Review, in
// Deck order: the Due cards reviewed and the New cards introduced. Like
// Today's keys it needs nothing but the Deck and Progress, so it is the same
// on any launch during the day.
func TodaysCards(deck Deck, progress Progress, today Date) Deck {
	var cards Deck
	for _, card := range deck {
		if p, reviewed := progress[card.Identity()]; reviewed && p.lastAnswered() == today {
			cards = append(cards, card)
		}
	}
	return cards
}
