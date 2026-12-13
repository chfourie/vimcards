package deck

import (
	"math/rand/v2"
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

// typedRunOver is a Deck Run over card alone, description side first, that
// takes Typed answers.
func typedRunOver(card core.Card) *core.DeckRun {
	run := core.NewDeckRun(core.Deck{card}, rand.NewPCG(1, 2), core.FirstSideDescription)
	run.TakeTypedAnswers()
	return run
}

func shippedCards(t *testing.T, packName string) []core.Card {
	t.Helper()
	pack, err := Shipped(packName)
	if err != nil {
		t.Fatalf("shipped %s Pack is invalid: %v", packName, err)
	}
	return pack.Cards
}

func TestEveryShippedCardHasACombinationVimcardsCanRead(t *testing.T) {
	for _, packName := range ShippedNames() {
		for _, card := range shippedCards(t, packName) {
			if !typedRunOver(card).AnsweredByTyping() {
				t.Errorf("%s Pack: vimcards cannot read %s %q", packName, card.Mode, card.Keys)
			}
		}
	}
}

func TestEveryShippedAlternateIsACombinationVimcardsCanRead(t *testing.T) {
	for _, packName := range ShippedNames() {
		for _, card := range shippedCards(t, packName) {
			for _, alternate := range card.Alternates {
				asCanonical := core.Card{Mode: card.Mode, Description: card.Description, Keys: alternate}
				if !typedRunOver(asCanonical).AnsweredByTyping() {
					t.Errorf("%s Pack: vimcards cannot read %q, an Alternate of %s %q", packName, alternate, card.Mode, card.Keys)
				}
			}
		}
	}
}

func TestShippedCardsWithPlaceholdersAndExCommandsAreGotByTypingThem(t *testing.T) {
	answers := []struct {
		pack  string
		card  core.Identity
		typed []string
	}{
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "f{char}"}, []string{"f", "x"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "r{char}"}, []string{"r", "<Space>"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "{count}G"}, []string{"4", "2", "G"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "{count}G"}, []string{"4", "2", "g", "g"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "{count}G"}, []string{":", "4"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "{count}gt"}, []string{"3", "g", "t"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "d{motion}"}, []string{"d"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "<{motion}"}, []string{"<"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "g~{motion}"}, []string{"g", "~"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: `"{reg}`}, []string{`"`, "a"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: `"_d{motion}`}, []string{`"`, "_", "d"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "q{reg}"}, []string{"q", "q"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "@{reg}"}, []string{"@", ":"}},
		{"vim", core.Identity{Mode: core.ModeInsert, Keys: "<C-r>{reg}"}, []string{"<C-r>", "0"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "m{a-z}"}, []string{"m", "a"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "m{A-Z}"}, []string{"m", "A"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "`{mark}"}, []string{"`", "a"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: "'{mark}"}, []string{"'", "'"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: ":w"}, []string{":", "w"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: ":e {file}"}, []string{":", "e", "<Space>"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: ":e {file}"}, []string{":", "e", "d", "i", "t", "<Space>"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: ":%s/{pattern}/{replacement}/gc"}, []string{":", "%", "s", "/"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: ":r !{cmd}"}, []string{":", "r", "<Space>", "!"}},
		{"vim", core.Identity{Mode: core.ModeNormal, Keys: ":v/{pattern}/{cmd}"}, []string{":", "g", "!", "/"}},
		{"lazyvim", core.Identity{Mode: core.ModeNormal, Keys: "f{char}"}, []string{"f", "x"}},
		{"lazyvim", core.Identity{Mode: core.ModeOperatorPending, Keys: "in{char}"}, []string{"i", "n", "("}},
	}
	for _, answer := range answers {
		card, found := cardWith(shippedCards(t, answer.pack), answer.card)
		if !found {
			t.Errorf("the %s Pack has no %s card %q", answer.pack, answer.card.Mode, answer.card.Keys)
			continue
		}
		run := typedRunOver(card)
		outcome := core.OutcomePending
		for i, key := range answer.typed {
			if outcome != core.OutcomePending {
				t.Errorf("%s %q: the answer was %v before %v of %v was typed", answer.pack, card.Keys, outcome, answer.typed[i:], answer.typed)
			}
			outcome = run.TypeKey(key)
		}
		if outcome != core.OutcomeGotIt {
			t.Errorf("%s %q: typing %v is %v, want got it", answer.pack, card.Keys, answer.typed, outcome)
		}
	}
}

func cardWith(cards []core.Card, identity core.Identity) (core.Card, bool) {
	for _, card := range cards {
		if card.Identity() == identity {
			return card, true
		}
	}
	return core.Card{}, false
}
