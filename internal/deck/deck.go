// Package deck ships the deck content embedded in the vimcards binary.
package deck

import (
	_ "embed"

	"github.com/chfourie/vimcards/internal/core"
)

//go:embed sample.yaml
var sampleYAML []byte

// Sample returns the embedded sample deck of real Vim cards.
func Sample() (core.Deck, error) {
	return core.ParseDeck(sampleYAML)
}
