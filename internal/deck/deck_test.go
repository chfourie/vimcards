package deck

import "testing"

// The embedded starter deck must parse and every card must pass schema
// validation (Starter goes through core.ParseDeck, which validates each card).
func TestStarterDeckIsValid(t *testing.T) {
	if _, err := Starter(); err != nil {
		t.Fatalf("embedded starter deck is invalid: %v", err)
	}
}

// The starter deck must be comprehensive: roughly 250 cards, covering every
// category from the PRD's category map plus "neovim defaults".
func TestStarterDeckIsComprehensive(t *testing.T) {
	d, err := Starter()
	if err != nil {
		t.Fatalf("embedded starter deck is invalid: %v", err)
	}

	const minCards = 240
	if len(d) < minCards {
		t.Errorf("starter deck has %d cards, want at least %d", len(d), minCards)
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
			t.Errorf("starter deck has no card in expected category %q", cat)
		}
	}
}

// The "neovim defaults" category must cover the Neovim-vs-Vim differences the
// PRD calls out.
func TestStarterDeckCoversNeovimDefaults(t *testing.T) {
	d, err := Starter()
	if err != nil {
		t.Fatalf("embedded starter deck is invalid: %v", err)
	}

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
