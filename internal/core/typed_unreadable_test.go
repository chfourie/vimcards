package core

import "testing"

func TestAPackWithNotationVimcardsCannotReadStillLoadsAndItsCardsAreSelfGraded(t *testing.T) {
	unreadable := []string{"<Plug>(surround){motion}", "<localleader>r", "<ScrollWheelUp>", "{motion}", "<F13>{char}"}
	yaml := "cards:\n"
	for _, keys := range unreadable {
		yaml += "  - mode: normal\n    description: does " + keys + "\n    keys: '" + keys + "'\n"
	}

	pack, err := ParsePack("mine", LayerOwn, []byte(yaml))
	if err != nil {
		t.Fatalf("the Pack failed to load: %v", err)
	}
	if len(pack.Cards) != len(unreadable) {
		t.Fatalf("the Pack loaded %d cards, want %d", len(pack.Cards), len(unreadable))
	}

	for _, card := range pack.Cards {
		selfGrades(t, typedRun(card), "a card vimcards cannot read")
	}
}

func TestAnAlternateVimcardsCannotReadIsNotMatchedButTheCardIsStillTyped(t *testing.T) {
	checkTypings(t, normal("f{char}", "<Plug>(find){char}", "<F13>"),
		typed(OutcomeGotIt, "f", "x"),
		typed(OutcomeMissedIt, "<F13>"),
		typed(OutcomeMissedIt, "<"),
	)
}
