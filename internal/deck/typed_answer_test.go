package deck

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

// typedRunOver is a Deck Run over card alone, description side first, that
// takes Typed answers in a terminal that reports every key.
func typedRunOver(card core.Card) *core.DeckRun {
	return typedRunOverIn(core.TerminalKitty, card)
}

func typedRunOverIn(terminal core.Terminal, card core.Card) *core.DeckRun {
	run := core.NewDeckRun(core.Deck{card}, rand.NewPCG(1, 2), core.FirstSideDescription, core.AnswerType)
	run.InTerminal(terminal)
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

// shippedKeys names a combination of a shipped card: the canonical one, or
// an Alternate of it.
type shippedKeys struct {
	pack string
	mode core.Mode
	keys string
}

func TestEveryShippedCardIsTypedInATerminalWithTheKittyKeyboardProtocol(t *testing.T) {
	for _, packName := range ShippedNames() {
		for _, card := range shippedCards(t, packName) {
			if !typedRunOver(card).AnsweredByTyping() {
				t.Errorf("%s Pack: %s %q is flipped in %v", packName, card.Mode, card.Keys, core.TerminalKitty)
			}
		}
	}
}

func TestTheShippedCardsThatFlipInATerminalWithoutTheKittyKeyboardProtocol(t *testing.T) {
	want := []shippedKeys{
		{"vim", core.ModeNormal, "<C-i>"},
		{"lazyvim", core.ModePicker, "<A-c>"},
		{"lazyvim", core.ModeNormal, "<C-/>"},
		{"lazyvim", core.ModeTerminal, "<C-/>"},
		{"lazyvim", core.ModeNormal, "<A-j>"},
	}

	var got []shippedKeys
	for _, packName := range ShippedNames() {
		cards := shippedCards(t, packName)
		flip := 0
		for _, card := range cards {
			if !typedRunOverIn(core.TerminalClassic, card).AnsweredByTyping() {
				got = append(got, shippedKeys{packName, card.Mode, card.Keys})
				flip++
			}
		}
		if counted := core.CardsThatFlip(cards, core.AnswerType, core.FirstSideDescription, core.TerminalClassic); counted != flip {
			t.Errorf("%s Pack: core counts %d cards that flip in %v, a Deck Run flips %d", packName, counted, core.TerminalClassic, flip)
		}
		if counted := core.CardsThatFlip(cards, core.AnswerType, core.FirstSideDescription, core.TerminalKitty); counted != 0 {
			t.Errorf("%s Pack: core counts %d cards that flip in %v, want none", packName, counted, core.TerminalKitty)
		}
	}

	assertSameKeys(t, "cards that flip in "+core.TerminalClassic.String(), got, want)
}

// alternatesMatchedIn lists the Alternates of the shipped Packs that are a
// Typed answer to their card in terminal, and those that are not.
func alternatesMatchedIn(t *testing.T, terminal core.Terminal) (matched, unmatched []shippedKeys) {
	t.Helper()
	for _, packName := range ShippedNames() {
		for _, card := range shippedCards(t, packName) {
			for _, alternate := range card.Alternates {
				asCanonical := core.Card{Mode: card.Mode, Description: card.Description, Keys: alternate}
				keys := shippedKeys{packName, card.Mode, alternate}
				if typedRunOverIn(terminal, asCanonical).AnsweredByTyping() {
					matched = append(matched, keys)
				} else {
					unmatched = append(unmatched, keys)
				}
			}
		}
	}
	return matched, unmatched
}

func TestTheShippedAlternatesThatAreNotMatched(t *testing.T) {
	pauseKey := shippedKeys{"vim", core.ModeCommand, "<C-c>"}

	_, unmatched := alternatesMatchedIn(t, core.TerminalKitty)
	assertSameKeys(t, "Alternates not matched in "+core.TerminalKitty.String(), unmatched, []shippedKeys{pauseKey})

	_, unmatched = alternatesMatchedIn(t, core.TerminalClassic)
	assertSameKeys(t, "Alternates not matched in "+core.TerminalClassic.String(), unmatched,
		[]shippedKeys{pauseKey, {"lazyvim", core.ModeExplorer, "<A-h>"}})
}

func TestTheShippedCardListingThePauseKeyAsAnAlternateIsStillTypedWithEsc(t *testing.T) {
	card, found := cardWith(shippedCards(t, "vim"), core.Identity{Mode: core.ModeCommand, Keys: "<Esc>"})
	if !found || !slices.Contains(card.Alternates, "<C-c>") {
		t.Fatalf("the vim Pack should have a command-mode <Esc> card listing <C-c> as an Alternate, got %+v", card)
	}

	for _, terminal := range []core.Terminal{core.TerminalClassic, core.TerminalKitty} {
		for _, escape := range []string{"<Esc>", "<C-[>"} {
			run := typedRunOverIn(terminal, card)
			if !run.AnsweredByTyping() {
				t.Fatalf("the card is flipped in %v, want it typed", terminal)
			}
			if got := run.TypeKey(escape); got != core.OutcomeGotIt {
				t.Errorf("typing %s in %v is %v, want got it", escape, terminal, got)
			}
		}
	}
}

func assertSameKeys(t *testing.T, what string, got, want []shippedKeys) {
	t.Helper()
	for _, keys := range got {
		if !slices.Contains(want, keys) {
			t.Errorf("%s: unexpected %s Pack %s %q", what, keys.pack, keys.mode, keys.keys)
		}
	}
	for _, keys := range want {
		if !slices.Contains(got, keys) {
			t.Errorf("%s: missing %s Pack %s %q", what, keys.pack, keys.mode, keys.keys)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%s: %d of them, want %d", what, len(got), len(want))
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
