package deck

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

func shippedLazyvim(t *testing.T) core.Pack {
	t.Helper()
	pack, err := Shipped("lazyvim")
	if err != nil {
		t.Fatalf("shipped lazyvim Pack is invalid: %v", err)
	}
	return pack
}

func TestShippedLazyvimPackIsInTheShippedLayer(t *testing.T) {
	pack := shippedLazyvim(t)
	if pack.Layer != core.LayerShipped {
		t.Errorf("lazyvim Pack is in the %s layer, want shipped", pack.Layer)
	}
	if !slices.Contains(ShippedNames(), "lazyvim") {
		t.Errorf("ShippedNames() = %v, want it to list lazyvim", ShippedNames())
	}
}

func TestFirstRunDoesNotSeedTheLazyvimPack(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "vimcards")

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	for _, p := range loaded.Packs {
		if p.Name == "lazyvim" && p.State != PackAvailable {
			t.Errorf("first run enabled the lazyvim Pack: %+v", loaded.Packs)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, PacksDirName, "lazyvim.yaml")); !os.IsNotExist(err) {
		t.Errorf("first run wrote a lazyvim Pack file (stat err=%v)", err)
	}
}

// Placing the Pack file by hand enables it, as the Packs screen does: its
// cards then take over the stock keys LazyVim changes.
func TestAHandPlacedLazyvimPackLayersOverTheVimPack(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir); err != nil {
		t.Fatalf("initial seeding Load: %v", err)
	}
	data, _ := shippedYAML("lazyvim")
	writePack(t, dir, "lazyvim", string(data))

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	wantLazyvim := PackInfo{Name: "lazyvim", Layer: core.LayerShipped, State: PackEnabled, Cards: len(shippedLazyvim(t).Cards)}
	if !slices.Contains(loaded.Packs, wantLazyvim) {
		t.Errorf("Packs = %+v, want them to include %+v", loaded.Packs, wantLazyvim)
	}
	for _, c := range loaded.Deck {
		if c.Identity() == (core.Identity{Mode: core.ModeNormal, Keys: "s"}) && c.Pack != "lazyvim" {
			t.Errorf("normal s comes from the %s Pack, want lazyvim", c.Pack)
		}
	}
}

func TestShippedLazyvimPackHasNoDuplicateCards(t *testing.T) {
	pack := shippedLazyvim(t)
	if _, err := core.Assemble([]core.Pack{pack}); err != nil {
		t.Errorf("lazyvim Pack does not assemble on its own: %v", err)
	}
}

func TestShippedLazyvimPackCountsByTier(t *testing.T) {
	counts := map[core.Tier]int{}
	cards := shippedLazyvim(t).Cards
	for _, c := range cards {
		counts[c.Tier]++
	}
	checks := []struct {
		what     string
		got      int
		min, max int
	}{
		{"cards", len(cards), 90, 130},
		{"essential cards", counts[core.TierEssential], 40, 60},
		{"useful cards", counts[core.TierUseful], 35, 55},
		{"rare cards", counts[core.TierRare], 10, 22},
	}
	for _, c := range checks {
		if c.got < c.min || c.got > c.max {
			t.Errorf("lazyvim Pack has %d %s, want %d to %d", c.got, c.what, c.min, c.max)
		}
	}
}

// Every lazyvim card sharing a mode and keys with a vim card replaces it, so
// the set of shared identities must be exactly the intended replacements: the
// keys LazyVim takes over plus the cards reworded for behaviour LazyVim
// changes without changing the key.
func TestShippedLazyvimPackReplacesExactlyTheIntendedVimCards(t *testing.T) {
	vim := map[core.Identity]bool{}
	for _, c := range shippedVimCards(t) {
		vim[c.Identity()] = true
	}

	normal := func(keys string) core.Identity { return core.Identity{Mode: core.ModeNormal, Keys: keys} }
	visual := func(keys string) core.Identity { return core.Identity{Mode: core.ModeVisual, Keys: keys} }
	textObject := func(keys string) core.Identity { return core.Identity{Mode: core.ModeOperatorPending, Keys: keys} }
	takenOver := []core.Identity{
		normal("s"), normal("S"), normal("H"), normal("L"), normal("<C-l>"), normal("gd"),
		{Mode: core.ModeInsert, Keys: "<C-s>"},
	}
	reworded := []core.Identity{
		normal("f{char}"), normal("F{char}"), normal("t{char}"), normal("T{char}"), normal(";"), normal(","),
		normal("n"), normal("N"),
		visual(">"), visual("<"),
		textObject(`i"`), textObject(`a"`), textObject("i'"), textObject("a'"),
		textObject("i("), textObject("a("), textObject("i{"), textObject("a{"),
		textObject("i["), textObject("a["), textObject("it"), textObject("at"),
	}
	want := append(takenOver, reworded...)
	for _, id := range want {
		if !vim[id] {
			t.Errorf("intended replacement %s %q has no card in the shipped vim Pack", id.Mode, id.Keys)
		}
	}

	var replaced []core.Identity
	for _, c := range shippedLazyvim(t).Cards {
		if vim[c.Identity()] {
			replaced = append(replaced, c.Identity())
		}
	}
	for _, id := range replaced {
		if !slices.Contains(want, id) {
			t.Errorf("lazyvim card %s %q unintentionally replaces a vim card", id.Mode, id.Keys)
		}
	}
	for _, id := range want {
		if !slices.Contains(replaced, id) {
			t.Errorf("lazyvim Pack does not replace vim card %s %q", id.Mode, id.Keys)
		}
	}
}

func TestShippedLazyvimPackHidesOnlyVimCards(t *testing.T) {
	vim := map[core.Identity]bool{}
	for _, c := range shippedVimCards(t) {
		vim[c.Identity()] = true
	}
	for _, h := range shippedLazyvim(t).Hides {
		if !vim[h] {
			t.Errorf("lazyvim hide %s %q matches no card in the shipped vim Pack", h.Mode, h.Keys)
		}
	}
}

// Stock actions whose key LazyVim takes over must survive as a card for the
// remaining way to perform them.
func TestShippedLazyvimPackCarriesTheSurvivingWayForDisplacedActions(t *testing.T) {
	have := map[core.Identity]bool{}
	for _, c := range shippedLazyvim(t).Cards {
		have[c.Identity()] = true
	}
	for displaced, survivor := range map[string]core.Identity{
		"normal s (substitute a character)":      {Mode: core.ModeNormal, Keys: "cl"},
		"normal S (substitute the line)":         {Mode: core.ModeNormal, Keys: "cc"},
		"normal H (top of window)":               {Mode: core.ModeVisual, Keys: "H"},
		"normal L (bottom of window)":            {Mode: core.ModeVisual, Keys: "L"},
		"normal <C-l> (clear highlight, redraw)": {Mode: core.ModeNormal, Keys: "<leader>ur"},
		"insert <C-s> (signature help)":          {Mode: core.ModeInsert, Keys: "<C-k>"},
	} {
		if !have[survivor] {
			t.Errorf("no card for %s %q, the surviving way to do %s", survivor.Mode, survivor.Keys, displaced)
		}
	}
}

func TestShippedLazyvimPackCoversItsTopics(t *testing.T) {
	present := map[string]bool{}
	for _, c := range shippedLazyvim(t).Cards {
		for _, cat := range c.Categories {
			present[cat] = true
		}
	}
	for _, cat := range []string{
		"find & search", "explorer", "lsp & code", "diagnostics", "git",
		"terminal & sessions", "ui toggles",
		"buffers & files", "windows/panes", "motions", "text objects", "insert mode",
	} {
		if !present[cat] {
			t.Errorf("lazyvim Pack has no card in expected category %q", cat)
		}
	}
}
