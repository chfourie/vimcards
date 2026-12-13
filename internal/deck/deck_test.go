package deck

import (
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

func shippedVimCards(t *testing.T) []core.Card {
	t.Helper()
	pack, err := Shipped("vim")
	if err != nil {
		t.Fatalf("shipped vim Pack is invalid: %v", err)
	}
	return pack.Cards
}

// The shipped vim Pack must parse, every card must pass schema validation,
// and it must assemble into a Deck on its own (no two cards share a mode and
// keys).
func TestShippedVimPackIsValid(t *testing.T) {
	pack, err := Shipped("vim")
	if err != nil {
		t.Fatalf("shipped vim Pack is invalid: %v", err)
	}
	if pack.Layer != core.LayerBase {
		t.Errorf("vim Pack is in the %s layer, want base", pack.Layer)
	}
	if _, err := core.Assemble([]core.Pack{pack}); err != nil {
		t.Errorf("shipped vim Pack does not assemble: %v", err)
	}
}

func TestShippedRejectsANameTheToolDoesNotShip(t *testing.T) {
	if _, err := Shipped("personal"); err == nil {
		t.Fatal("expected an error for a Pack the tool does not ship, got nil")
	}
}

// The vim Pack must be comprehensive: roughly 250 cards, covering every
// category from the PRD's category map plus "neovim defaults".
func TestShippedVimPackIsComprehensive(t *testing.T) {
	d := shippedVimCards(t)

	const minCards = 240
	if len(d) < minCards {
		t.Errorf("vim Pack has %d cards, want at least %d", len(d), minCards)
	}

	present := map[string]bool{}
	for _, c := range d {
		for _, cat := range c.Categories {
			present[cat] = true
		}
	}
	expected := []string{
		"motions",
		"scrolling & jumps",
		"editing",
		"insert mode",
		"text objects",
		"operators & counts",
		"visual mode",
		"search & replace",
		"registers & macros",
		"windows/panes",
		"tabs",
		"buffers & files",
		"marks",
		"folding",
		"case & numbers",
		"indent & format",
		"command-line mode",
		"neovim defaults",
	}
	for _, cat := range expected {
		if !present[cat] {
			t.Errorf("vim Pack has no card in expected category %q", cat)
		}
	}
}

// The "neovim defaults" category must cover the Neovim-vs-Vim differences the
// PRD calls out.
func TestShippedVimPackCoversNeovimDefaults(t *testing.T) {
	d := shippedVimCards(t)

	keys := map[string]bool{}
	for _, c := range d {
		for _, cat := range c.Categories {
			if cat == "neovim defaults" {
				keys[c.Keys] = true
			}
		}
	}
	for _, want := range []string{
		"Y", "Q", "gcc", "gc{motion}", "gc",
		"]d", "[d", "<C-w>d", "K", "<C-l>", `<C-\><C-n>`,
	} {
		if !keys[want] {
			t.Errorf("neovim defaults category is missing a card with keys %q", want)
		}
	}
}
