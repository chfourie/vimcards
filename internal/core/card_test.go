package core

import (
	"strings"
	"testing"
)

func TestParseDeckFullSchema(t *testing.T) {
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
	deck, err := ParseDeck([]byte(src))
	if err != nil {
		t.Fatalf("ParseDeck returned error: %v", err)
	}
	if len(deck) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(deck))
	}
	c := deck[0]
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
	if got := deck[1]; got.Alternates != nil || got.Categories != nil {
		t.Errorf("optional fields should be empty, got %+v", got)
	}
}

func TestParseDeckRejectsUnknownMode(t *testing.T) {
	src := `
cards:
  - mode: turbo
    description: Something
    keys: x
`
	_, err := ParseDeck([]byte(src))
	if err == nil {
		t.Fatal("expected error for unknown mode, got nil")
	}
	if !strings.Contains(err.Error(), "turbo") {
		t.Errorf("error should name the bad mode, got: %v", err)
	}
}

func TestParseDeckAcceptsEveryKnownMode(t *testing.T) {
	for _, m := range []Mode{
		ModeNormal, ModeInsert, ModeVisual, ModeVisualLine, ModeVisualBlock,
		ModeCommand, ModeOperatorPending, ModeTerminal, ModeAny,
	} {
		src := "cards:\n  - mode: " + string(m) + "\n    description: d\n    keys: k\n"
		if _, err := ParseDeck([]byte(src)); err != nil {
			t.Errorf("mode %q rejected: %v", m, err)
		}
	}
}

func TestParseDeckRejectsMissingRequiredFields(t *testing.T) {
	cases := map[string]string{
		"missing mode":        "cards:\n  - description: d\n    keys: k\n",
		"missing description": "cards:\n  - mode: normal\n    keys: k\n",
		"missing keys":        "cards:\n  - mode: normal\n    description: d\n",
	}
	for name, src := range cases {
		if _, err := ParseDeck([]byte(src)); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}

func TestParseDeckRejectsMalformedYAML(t *testing.T) {
	if _, err := ParseDeck([]byte("cards: [::")); err == nil {
		t.Fatal("expected error for malformed YAML, got nil")
	}
}

func TestParseDeckRejectsEmptyDeck(t *testing.T) {
	if _, err := ParseDeck([]byte("cards: []")); err == nil {
		t.Fatal("expected error for empty deck, got nil")
	}
}
