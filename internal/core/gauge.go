package core

const knownFromBox = 3

// Gauge is the setup menu's view of today's workload and of how much of the
// essential Tier is Known.
type Gauge struct {
	Due            int
	New            int
	EssentialKnown int
	EssentialTotal int
}

// Summarize returns the Gauge for the Daily Review that would start today
// over deck with the given Ration.
func Summarize(deck Deck, progress Progress, today Date, ration int) Gauge {
	rationLeft := max(0, ration-progress.introducedOn(today))
	g := Gauge{
		Due: len(dueCards(deck, progress, today)),
		New: min(rationLeft, len(newCardsInIntroductionOrder(deck, progress))),
	}
	for _, card := range deck {
		if card.Tier != TierEssential {
			continue
		}
		g.EssentialTotal++
		if p, reviewed := progress[card.Identity()]; reviewed && p.Box >= knownFromBox {
			g.EssentialKnown++
		}
	}
	return g
}
