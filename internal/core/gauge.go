package core

const knownFromBox = 3

// Gauge is the setup menu's view of today's Due cards, the New cards left to
// pull and how much of the essential Tier is Known.
type Gauge struct {
	Due            int
	New            int
	EssentialKnown int
	EssentialTotal int
}

// Summarize returns the Gauge for the Daily Review that would start today
// over deck.
func Summarize(deck Deck, progress Progress, today Date) Gauge {
	g := Gauge{Due: len(dueCards(deck, progress, today))}
	for _, card := range deck {
		if _, reviewed := progress[card.Identity()]; !reviewed {
			g.New++
		}
		if effectiveTier(card) != TierEssential {
			continue
		}
		g.EssentialTotal++
		if p, reviewed := progress[card.Identity()]; reviewed && p.Box >= knownFromBox {
			g.EssentialKnown++
		}
	}
	return g
}
