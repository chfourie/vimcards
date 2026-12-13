package core

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// Layer is a Pack's rank when the Deck is assembled: a card in a higher
// layer replaces a lower-layer card with the same mode and keys.
type Layer int

const (
	LayerBase Layer = iota
	LayerShipped
	LayerOwn
)

func (l Layer) String() string {
	switch l {
	case LayerBase:
		return "base"
	case LayerShipped:
		return "shipped"
	default:
		return "own"
	}
}

// Pack is a named set of cards in one layer. Hides name lower-layer cards
// the Pack removes from the Deck without replacing them.
type Pack struct {
	Name  string
	Layer Layer
	Cards []Card
	Hides []Identity
}

type packFile struct {
	Cards []Card     `yaml:"cards"`
	Hides []Identity `yaml:"hides"`
}

// ParsePack parses and validates a YAML Pack file: a top-level `cards` list
// where each card has `mode` (fixed vocabulary), `description`, `keys`, and
// optional `alternates`, `categories` and `tier` (absent means useful), plus
// an optional top-level `hides` list of `mode` and `keys` pairs. It returns
// a descriptive error naming the offending card or hide.
func ParsePack(name string, layer Layer, data []byte) (Pack, error) {
	var file packFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return Pack{}, fmt.Errorf("not valid YAML: %w", err)
	}
	if len(file.Cards) == 0 && len(file.Hides) == 0 {
		return Pack{}, fmt.Errorf("no cards and no hides")
	}
	for i, c := range file.Cards {
		if err := validateCard(c); err != nil {
			return Pack{}, fmt.Errorf("card %d: %w", i+1, err)
		}
		if c.Tier == "" {
			file.Cards[i].Tier = TierUseful
		}
	}
	for i, h := range file.Hides {
		if err := validateHide(h); err != nil {
			return Pack{}, fmt.Errorf("hide %d: %w", i+1, err)
		}
	}
	return Pack{Name: name, Layer: layer, Cards: file.Cards, Hides: file.Hides}, nil
}

func validateHide(h Identity) error {
	if err := validateMode(h.Mode); err != nil {
		return err
	}
	if h.Keys == "" {
		return fmt.Errorf("missing required field %q", "keys")
	}
	return nil
}
