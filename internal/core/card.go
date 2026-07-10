// Package core owns all drill logic for vimcards (per ADR-0001): deck
// parsing and validation, and the drill-session state machines. Frontends
// are thin views over this package.
package core

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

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

// Card is a single learnable fact. The description side carries Mode and
// Description; the keys side carries the canonical combination (Keys) and
// any Alternates.
type Card struct {
	Mode        Mode     `yaml:"mode"`
	Description string   `yaml:"description"`
	Keys        string   `yaml:"keys"`
	Alternates  []string `yaml:"alternates,omitempty"`
	Categories  []string `yaml:"categories,omitempty"`
}

// Deck is a collection of cards available to drill.
type Deck []Card

type deckFile struct {
	Cards []Card `yaml:"cards"`
}

// ParseDeck parses and validates a YAML deck: a top-level `cards` list where
// each card has `mode` (fixed vocabulary), `description`, `keys`, and
// optional `alternates` and `categories`. It returns a descriptive error on
// malformed YAML, unknown modes, or missing required fields.
func ParseDeck(data []byte) (Deck, error) {
	var file deckFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("deck is not valid YAML: %w", err)
	}
	if len(file.Cards) == 0 {
		return nil, fmt.Errorf("deck contains no cards")
	}
	for i, c := range file.Cards {
		if err := validateCard(c); err != nil {
			return nil, fmt.Errorf("card %d: %w", i+1, err)
		}
	}
	return Deck(file.Cards), nil
}

func validateCard(c Card) error {
	switch {
	case c.Mode == "":
		return fmt.Errorf("missing required field %q", "mode")
	case !validModes[c.Mode]:
		return fmt.Errorf("unknown mode %q (valid modes: normal, insert, visual, visual-line, visual-block, command, operator-pending, terminal, any)", c.Mode)
	case c.Description == "":
		return fmt.Errorf("missing required field %q", "description")
	case c.Keys == "":
		return fmt.Errorf("missing required field %q", "keys")
	}
	return nil
}
