package core

import (
	"strings"
	"testing"
)

func normalCard(keys, description string) Card {
	return Card{Mode: ModeNormal, Keys: keys, Description: description}
}

// dealt lists an assembled Deck as "pack:keys=description" so a test can
// assert order, content and attribution in one comparison.
func dealt(deck Deck) string {
	parts := make([]string, len(deck))
	for i, c := range deck {
		parts[i] = c.Pack + ":" + c.Keys + "=" + c.Description
	}
	return strings.Join(parts, " ")
}

func TestAssembleTakesPacksInLayerOrderThenByNameKeepingFileOrder(t *testing.T) {
	packs := []Pack{
		{Name: "zed", Layer: LayerOwn, Cards: []Card{normalCard("z2", "z two"), normalCard("z1", "z one")}},
		{Name: "lazyvim", Layer: LayerShipped, Cards: []Card{normalCard("l", "lazy")}},
		{Name: "alpha", Layer: LayerOwn, Cards: []Card{normalCard("a", "alpha")}},
		{Name: "vim", Layer: LayerBase, Cards: []Card{normalCard("w", "word"), normalCard("b", "back")}},
	}

	deck, err := Assemble(packs)
	if err != nil {
		t.Fatalf("Assemble returned error: %v", err)
	}
	want := "vim:w=word vim:b=back lazyvim:l=lazy alpha:a=alpha zed:z2=z two zed:z1=z one"
	if got := dealt(deck); got != want {
		t.Errorf("Deck = %s\n want %s", got, want)
	}
}

func TestAssembleReplacesALowerLayerCardWithTheSameModeAndKeys(t *testing.T) {
	packs := []Pack{
		{Name: "vim", Layer: LayerBase, Cards: []Card{
			normalCard("s", "substitute"), normalCard("w", "word"), normalCard("H", "top of window"),
		}},
		{Name: "lazyvim", Layer: LayerShipped, Cards: []Card{
			normalCard("H", "previous buffer"), normalCard("s", "flash jump"),
		}},
		{Name: "personal", Layer: LayerOwn, Cards: []Card{normalCard("s", "my own s")}},
	}

	deck, err := Assemble(packs)
	if err != nil {
		t.Fatalf("Assemble returned error: %v", err)
	}
	want := "vim:w=word lazyvim:H=previous buffer personal:s=my own s"
	if got := dealt(deck); got != want {
		t.Errorf("Deck = %s\n want %s", got, want)
	}
}

func TestAssembleKeepsCardsThatShareKeysButNotMode(t *testing.T) {
	packs := []Pack{
		{Name: "vim", Layer: LayerBase, Cards: []Card{
			{Mode: ModeInsert, Keys: "<C-s>", Description: "insert stock"},
			{Mode: ModeNormal, Keys: "<C-s>", Description: "normal stock"},
		}},
		{Name: "lazyvim", Layer: LayerShipped, Cards: []Card{
			{Mode: ModeInsert, Keys: "<C-s>", Description: "save file"},
		}},
	}

	deck, err := Assemble(packs)
	if err != nil {
		t.Fatalf("Assemble returned error: %v", err)
	}
	want := "vim:<C-s>=normal stock lazyvim:<C-s>=save file"
	if got := dealt(deck); got != want {
		t.Errorf("Deck = %s\n want %s", got, want)
	}
}

func TestAssembleKeepsAContextCardApartFromTheStockCardWithTheSameKeys(t *testing.T) {
	packs := []Pack{
		{Name: "vim", Layer: LayerBase, Cards: []Card{normalCard("a", "append")}},
		{Name: "lazyvim", Layer: LayerShipped, Cards: []Card{
			{Mode: ModeExplorer, Keys: "a", Description: "add a file"},
			{Mode: ModePicker, Keys: "a", Description: "type a"},
		}},
	}

	deck, err := Assemble(packs)
	if err != nil {
		t.Fatalf("Assemble returned error: %v", err)
	}
	want := "vim:a=append lazyvim:a=add a file lazyvim:a=type a"
	if got := dealt(deck); got != want {
		t.Errorf("Deck = %s\n want %s", got, want)
	}
}

func TestAssembleHidesALowerLayerCard(t *testing.T) {
	packs := []Pack{
		{Name: "vim", Layer: LayerBase, Cards: []Card{normalCard("grn", "rename"), normalCard("w", "word")}},
		{Name: "lazyvim", Layer: LayerShipped,
			Cards: []Card{normalCard("l", "lazy")},
			Hides: []Identity{{ModeNormal, "grn"}}},
	}

	deck, err := Assemble(packs)
	if err != nil {
		t.Fatalf("Assemble returned error: %v", err)
	}
	want := "vim:w=word lazyvim:l=lazy"
	if got := dealt(deck); got != want {
		t.Errorf("Deck = %s\n want %s", got, want)
	}
}

func TestAssembleIgnoresAHideThatMatchesNothing(t *testing.T) {
	packs := []Pack{
		{Name: "vim", Layer: LayerBase, Cards: []Card{normalCard("w", "word")}},
		{Name: "personal", Layer: LayerOwn, Hides: []Identity{{ModeNormal, "gone"}, {ModeInsert, "w"}}},
	}

	deck, err := Assemble(packs)
	if err != nil {
		t.Fatalf("Assemble returned error: %v", err)
	}
	if got, want := dealt(deck), "vim:w=word"; got != want {
		t.Errorf("Deck = %s\n want %s", got, want)
	}
}

func TestAssembleHideLeavesCardsInItsOwnAndHigherLayersAlone(t *testing.T) {
	packs := []Pack{
		{Name: "lazyvim", Layer: LayerShipped,
			Cards: []Card{normalCard("s", "flash jump")},
			Hides: []Identity{{ModeNormal, "s"}, {ModeNormal, "x"}}},
		{Name: "personal", Layer: LayerOwn, Cards: []Card{normalCard("x", "my x")}},
	}

	deck, err := Assemble(packs)
	if err != nil {
		t.Fatalf("Assemble returned error: %v", err)
	}
	want := "lazyvim:s=flash jump personal:x=my x"
	if got := dealt(deck); got != want {
		t.Errorf("Deck = %s\n want %s", got, want)
	}
}

func TestAssembleRejectsTwoPacksInOneLayerDefiningTheSameModeAndKeys(t *testing.T) {
	packs := []Pack{
		{Name: "vim", Layer: LayerBase, Cards: []Card{normalCard("gd", "go to definition")}},
		{Name: "work", Layer: LayerOwn, Cards: []Card{normalCard("gd", "work definition")}},
		{Name: "home", Layer: LayerOwn, Cards: []Card{normalCard("gd", "home definition")}},
	}

	_, err := Assemble(packs)
	if err == nil {
		t.Fatal("expected a same-layer clash error, got nil")
	}
	for _, want := range []string{"home", "work", "normal", "gd"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should name %q, got: %v", want, err)
		}
	}
}

func TestAssembleRejectsOnePackDefiningTheSameModeAndKeysTwice(t *testing.T) {
	packs := []Pack{
		{Name: "vim", Layer: LayerBase, Cards: []Card{
			{Mode: ModeVisual, Keys: "o", Description: "other end"},
			{Mode: ModeVisual, Keys: "o", Description: "other end again"},
		}},
	}

	_, err := Assemble(packs)
	if err == nil {
		t.Fatal("expected a same-layer clash error, got nil")
	}
	for _, want := range []string{"vim", "visual", `"o"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should name %s, got: %v", want, err)
		}
	}
}

func TestAssembleRejectsADeckLeftWithNoCards(t *testing.T) {
	packs := []Pack{
		{Name: "vim", Layer: LayerBase, Cards: []Card{normalCard("w", "word")}},
		{Name: "personal", Layer: LayerOwn, Hides: []Identity{{ModeNormal, "w"}}},
	}

	if _, err := Assemble(packs); err == nil {
		t.Fatal("expected an error for a Deck with no cards, got nil")
	}
	if _, err := Assemble(nil); err == nil {
		t.Fatal("expected an error for no Packs, got nil")
	}
}
