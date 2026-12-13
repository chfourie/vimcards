package core

import (
	"fmt"
	"math/rand/v2"
)

// FirstSide is the drill setting choosing which side a card shows before
// flipping: description, keys, or random (decided independently per card
// presentation). It is chosen once per drill (e.g. via a CLI flag) and
// resolved to a concrete Side each time a card is presented.
type FirstSide string

const (
	FirstSideDescription FirstSide = "description"
	FirstSideKeys        FirstSide = "keys"
	FirstSideRandom      FirstSide = "random"
)

// ParseFirstSide validates a FirstSide setting from user input (e.g. a CLI
// flag), returning a descriptive error for anything outside description,
// keys, or random.
func ParseFirstSide(s string) (FirstSide, error) {
	switch FirstSide(s) {
	case FirstSideDescription, FirstSideKeys, FirstSideRandom:
		return FirstSide(s), nil
	default:
		return "", fmt.Errorf("unknown first side %q (valid: description, keys, random)", s)
	}
}

// Side is the concrete face of a Card being shown: the description side
// (mode + description) or the keys side (canonical combination +
// alternates). Unlike FirstSide, Side never holds "random" — random is
// resolved to one or the other before a card is presented.
type Side string

const (
	SideDescription Side = "description"
	SideKeys        Side = "keys"
)

func (s Side) other() Side {
	if s == SideKeys {
		return SideDescription
	}
	return SideKeys
}

// fixed is the one Side this First side deals every card on, with ok=false
// for random, which has none.
func (f FirstSide) fixed() (side Side, ok bool) {
	switch f {
	case FirstSideRandom:
		return "", false
	case FirstSideKeys:
		return SideKeys, true
	default:
		return SideDescription, true
	}
}

// deals reports whether a drill with this First side ever deals a card on
// side.
func (f FirstSide) deals(side Side) bool {
	fixed, ok := f.fixed()
	return !ok || fixed == side
}

// resolve decides the concrete Side to present next per this FirstSide
// setting: fixed to description or keys, or drawn fresh from rng each time
// it is called when random. Shared by DeckRun and EndlessRun so every card
// presentation, including re-queues and endless draws, is resolved the same
// way.
func (f FirstSide) resolve(rng *rand.Rand) Side {
	if side, ok := f.fixed(); ok {
		return side
	}
	if rng.IntN(2) == 0 {
		return SideDescription
	}
	return SideKeys
}
