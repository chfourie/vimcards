// Package core owns all drill logic for vimcards (per ADR-0001): Pack
// parsing and validation, Deck assembly, and the drill-session state
// machines. Frontends
// are thin views over this package.
package core

import "fmt"

// Mode is the Vim mode a Card applies to, from a fixed vocabulary.
type Mode string

const (
	ModeNormal          Mode = "normal"
	ModeInsert          Mode = "insert"
	ModeVisual          Mode = "visual"
	ModeVisualLine      Mode = "visual-line"
	ModeVisualBlock     Mode = "visual-block"
	ModeCommand         Mode = "command"
	ModeOperatorPending Mode = "operator-pending"
	ModeTerminal        Mode = "terminal"
	ModeAny             Mode = "any"
)

var validModes = map[Mode]bool{
	ModeNormal: true, ModeInsert: true, ModeVisual: true,
	ModeVisualLine: true, ModeVisualBlock: true, ModeCommand: true,
	ModeOperatorPending: true, ModeTerminal: true, ModeAny: true,
}

// Tier is a card's importance for day-to-day editing.
type Tier string

const (
	TierEssential Tier = "essential"
	TierUseful    Tier = "useful"
	TierRare      Tier = "rare"
)

var validTiers = map[Tier]bool{TierEssential: true, TierUseful: true, TierRare: true}

// effectiveTier is the card's Tier, useful for a card without one.
func effectiveTier(card Card) Tier {
	if card.Tier == "" {
		return TierUseful
	}
	return card.Tier
}

// Card is a single learnable fact. The description side carries Mode and
// Description; the keys side carries the canonical combination (Keys) and
// any Alternates. Pack names the Pack an assembled Deck took the card from.
type Card struct {
	Mode        Mode     `yaml:"mode"`
	Description string   `yaml:"description"`
	Keys        string   `yaml:"keys"`
	Alternates  []string `yaml:"alternates,omitempty"`
	Categories  []string `yaml:"categories,omitempty"`
	Tier        Tier     `yaml:"tier,omitempty"`
	Pack        string   `yaml:"-"`
}

// Identity is what makes a card that card: its mode and canonical
// combination. No two cards in the Deck share an Identity.
type Identity struct {
	Mode Mode   `yaml:"mode"`
	Keys string `yaml:"keys"`
}

func (c Card) Identity() Identity {
	return Identity{Mode: c.Mode, Keys: c.Keys}
}

// Deck is the collection of cards available to the user: the cards of every
// enabled Pack after layering (see Assemble).
type Deck []Card

func validateCard(c Card) error {
	if err := validateMode(c.Mode); err != nil {
		return err
	}
	switch {
	case c.Description == "":
		return fmt.Errorf("missing required field %q", "description")
	case c.Keys == "":
		return fmt.Errorf("missing required field %q", "keys")
	case c.Tier != "" && !validTiers[c.Tier]:
		return fmt.Errorf("unknown tier %q (valid tiers: essential, useful, rare)", c.Tier)
	}
	return nil
}

func validateMode(m Mode) error {
	switch {
	case m == "":
		return fmt.Errorf("missing required field %q", "mode")
	case !validModes[m]:
		return fmt.Errorf("unknown mode %q (valid modes: normal, insert, visual, visual-line, visual-block, command, operator-pending, terminal, any)", m)
	}
	return nil
}
