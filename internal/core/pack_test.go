package core

import (
	"strings"
	"testing"
)

func TestParsePackFullSchema(t *testing.T) {
	src := `
cards:
  - mode: normal
    description: Save the file and quit
    keys: ZZ
    alternates: [":wq", ":x"]
    categories: ["buffers & files"]
  - mode: insert
    description: Leave insert mode
    keys: <Esc>
`
	pack, err := ParsePack("vim", LayerBase, []byte(src))
	if err != nil {
		t.Fatalf("ParsePack returned error: %v", err)
	}
	if pack.Name != "vim" || pack.Layer != LayerBase {
		t.Errorf("pack = %q in layer %v, want vim in the base layer", pack.Name, pack.Layer)
	}
	if len(pack.Cards) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(pack.Cards))
	}
	c := pack.Cards[0]
	if c.Mode != ModeNormal {
		t.Errorf("mode = %q, want %q", c.Mode, ModeNormal)
	}
	if c.Description != "Save the file and quit" {
		t.Errorf("description = %q", c.Description)
	}
	if c.Keys != "ZZ" {
		t.Errorf("keys = %q", c.Keys)
	}
	if len(c.Alternates) != 2 || c.Alternates[0] != ":wq" || c.Alternates[1] != ":x" {
		t.Errorf("alternates = %v", c.Alternates)
	}
	if len(c.Categories) != 1 || c.Categories[0] != "buffers & files" {
		t.Errorf("categories = %v", c.Categories)
	}
	// Alternates and categories are optional.
	if got := pack.Cards[1]; got.Alternates != nil || got.Categories != nil {
		t.Errorf("optional fields should be empty, got %+v", got)
	}
}

func TestParsePackRejectsUnknownMode(t *testing.T) {
	src := `
cards:
  - mode: turbo
    description: Something
    keys: x
`
	_, err := ParsePack("mine", LayerOwn, []byte(src))
	if err == nil {
		t.Fatal("expected error for unknown mode, got nil")
	}
	if !strings.Contains(err.Error(), "turbo") {
		t.Errorf("error should name the bad mode, got: %v", err)
	}
}

func TestParsePackRejectsAnUnknownContextNamingTheKnownOnes(t *testing.T) {
	src := "cards:\n  - mode: neo-tree\n    description: d\n    keys: a\n"
	_, err := ParsePack("mine", LayerOwn, []byte(src))
	if err == nil {
		t.Fatal("expected error for unknown mode, got nil")
	}
	for _, want := range []string{"neo-tree", "explorer", "picker"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %q, got: %v", want, err)
		}
	}
}

func TestAContextCardHasADifferentIdentityFromTheNormalCardWithTheSameKeys(t *testing.T) {
	normal := Card{Mode: ModeNormal, Keys: "a"}
	for _, m := range []Mode{ModeExplorer, ModePicker} {
		if (Card{Mode: m, Keys: "a"}).Identity() == normal.Identity() {
			t.Errorf("%s a shares its identity with normal a", m)
		}
	}
}

func TestParsePackAcceptsEveryKnownMode(t *testing.T) {
	for _, m := range []Mode{
		ModeNormal, ModeInsert, ModeVisual, ModeVisualLine, ModeVisualBlock,
		ModeCommand, ModeOperatorPending, ModeTerminal, ModeAny,
		ModeExplorer, ModePicker,
	} {
		src := "cards:\n  - mode: " + string(m) + "\n    description: d\n    keys: k\n"
		if _, err := ParsePack("mine", LayerOwn, []byte(src)); err != nil {
			t.Errorf("mode %q rejected: %v", m, err)
		}
	}
}

func TestParsePackRejectsMissingRequiredFields(t *testing.T) {
	cases := map[string]string{
		"missing mode":        "cards:\n  - description: d\n    keys: k\n",
		"missing description": "cards:\n  - mode: normal\n    keys: k\n",
		"missing keys":        "cards:\n  - mode: normal\n    description: d\n",
	}
	for name, src := range cases {
		if _, err := ParsePack("mine", LayerOwn, []byte(src)); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}

func TestParsePackRejectsMalformedYAML(t *testing.T) {
	if _, err := ParsePack("mine", LayerOwn, []byte("cards: [::")); err == nil {
		t.Fatal("expected error for malformed YAML, got nil")
	}
}

func TestParsePackRejectsPackWithNoCardsAndNoHides(t *testing.T) {
	if _, err := ParsePack("mine", LayerOwn, []byte("cards: []")); err == nil {
		t.Fatal("expected error for an empty Pack, got nil")
	}
}

func TestParsePackReadsEachTier(t *testing.T) {
	src := `
cards:
  - mode: normal
    description: Change inner word
    keys: ciw
    tier: essential
  - mode: normal
    description: Join lines
    keys: J
    tier: useful
  - mode: normal
    description: Toggle a fold
    keys: za
    tier: rare
`
	pack, err := ParsePack("vim", LayerBase, []byte(src))
	if err != nil {
		t.Fatalf("ParsePack returned error: %v", err)
	}
	want := []Tier{TierEssential, TierUseful, TierRare}
	for i, c := range pack.Cards {
		if c.Tier != want[i] {
			t.Errorf("card %q tier = %q, want %q", c.Keys, c.Tier, want[i])
		}
	}
}

func TestParsePackTreatsACardWithoutATierAsUseful(t *testing.T) {
	src := "cards:\n  - mode: normal\n    description: d\n    keys: k\n"
	pack, err := ParsePack("mine", LayerOwn, []byte(src))
	if err != nil {
		t.Fatalf("ParsePack returned error: %v", err)
	}
	if got := pack.Cards[0].Tier; got != TierUseful {
		t.Errorf("tier = %q, want %q", got, TierUseful)
	}
}

func TestParsePackRejectsUnknownTierNamingTheCard(t *testing.T) {
	src := `
cards:
  - mode: normal
    description: ok
    keys: k
  - mode: normal
    description: bad
    keys: b
    tier: vital
`
	_, err := ParsePack("mine", LayerOwn, []byte(src))
	if err == nil {
		t.Fatal("expected error for unknown tier, got nil")
	}
	if !strings.Contains(err.Error(), "card 2") || !strings.Contains(err.Error(), "vital") {
		t.Errorf("error should name the card and the bad tier, got: %v", err)
	}
}

func TestParsePackReadsHides(t *testing.T) {
	src := `
hides:
  - mode: normal
    keys: grn
  - mode: insert
    keys: <C-s>
cards:
  - mode: normal
    description: d
    keys: k
`
	pack, err := ParsePack("mine", LayerOwn, []byte(src))
	if err != nil {
		t.Fatalf("ParsePack returned error: %v", err)
	}
	want := []Identity{{ModeNormal, "grn"}, {ModeInsert, "<C-s>"}}
	if len(pack.Hides) != len(want) {
		t.Fatalf("hides = %v, want %v", pack.Hides, want)
	}
	for i, h := range pack.Hides {
		if h != want[i] {
			t.Errorf("hide %d = %v, want %v", i+1, h, want[i])
		}
	}
}

func TestParsePackAcceptsAPackOfOnlyHides(t *testing.T) {
	src := "hides:\n  - mode: normal\n    keys: grn\n"
	pack, err := ParsePack("mine", LayerOwn, []byte(src))
	if err != nil {
		t.Fatalf("ParsePack returned error: %v", err)
	}
	if len(pack.Cards) != 0 || len(pack.Hides) != 1 {
		t.Errorf("pack = %+v, want no cards and one hide", pack)
	}
}

func TestParsePackRejectsMalformedHidesNamingTheHide(t *testing.T) {
	cases := map[string]struct{ src, want string }{
		"unknown mode": {"hides:\n  - mode: normal\n    keys: a\n  - mode: turbo\n    keys: b\n", "turbo"},
		"missing mode": {"hides:\n  - mode: normal\n    keys: a\n  - keys: b\n", "mode"},
		"missing keys": {"hides:\n  - mode: normal\n    keys: a\n  - mode: normal\n", "keys"},
	}
	for name, c := range cases {
		_, err := ParsePack("mine", LayerOwn, []byte(c.src))
		if err == nil {
			t.Errorf("%s: expected error, got nil", name)
			continue
		}
		if !strings.Contains(err.Error(), "hide 2") || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error should name hide 2 and %q, got: %v", name, c.want, err)
		}
	}
}
