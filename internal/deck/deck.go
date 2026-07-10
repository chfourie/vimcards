// Package deck ships the deck content embedded in the vimcards binary.
package deck

import (
	_ "embed"

	"github.com/chfourie/vimcards/internal/core"
)

//go:embed starter.yaml
var starterYAML []byte

// Starter returns the embedded starter deck: comprehensive core Vim coverage
// plus Neovim-specific defaults.
func Starter() (core.Deck, error) {
	return core.ParseDeck(starterYAML)
}
