package core

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// typedEndless is an Endless Mode drill over deck that takes Typed answers.
func typedEndless(deck Deck, firstSide FirstSide) *EndlessRun {
	run := NewEndlessRun(deck, rand.NewPCG(1, 1), firstSide)
	run.TakeTypedAnswers()
	return run
}

func TestInEndlessModeTypingACardsKeysShowsGotItAndTheKeysSideUntilTheNextCard(t *testing.T) {
	run := typedEndless(testDeck(5), FirstSideDescription)
	card := run.Current()

	if !run.AnsweredByTyping() || run.VisibleSide() != SideDescription {
		t.Fatal("a description-first Endless Mode card should be answered by typing")
	}
	if got := typeInto(run, "k"); got != OutcomePending {
		t.Fatalf("after the k of %s the answer is %v, want pending", card.Keys, got)
	}
	if got := typeInto(run, keyPresses(card.Keys)[1:]...); got != OutcomeGotIt {
		t.Fatalf("after %s the answer is %v, want got it", card.Keys, got)
	}
	if run.Current().Keys != card.Keys || run.VisibleSide() != SideKeys || run.TypedAnswer().Outcome != OutcomeGotIt {
		t.Fatal("after a Typed answer the drill should show the outcome and the card's keys side until the user moves on")
	}

	run.Advance()

	if run.Current().Keys == card.Keys {
		t.Fatalf("moving on dealt %q again", card.Keys)
	}
	if answer := run.TypedAnswer(); !run.AnsweredByTyping() || run.VisibleSide() != SideDescription ||
		answer.Outcome != OutcomePending || len(answer.Typed) != 0 {
		t.Error("the next card should be dealt description side first for a fresh Typed answer")
	}
}

func TestInEndlessModeAWrongKeyShowsMissedItAndNothingIsGraded(t *testing.T) {
	run := typedEndless(testDeck(3), FirstSideDescription)

	dealt := map[string]int{}
	previous := ""
	for range 300 {
		card := run.Current()
		if card.Keys == previous {
			t.Fatalf("%q was dealt twice in a row after a miss, want a missed card dealt like any other", card.Keys)
		}
		previous = card.Keys
		dealt[card.Keys]++

		if got := typeInto(run, "k", "z", "k"); got != OutcomeMissedIt {
			t.Fatalf("typing kz for %s is %v, want missed it", card.Keys, got)
		}
		if got, want := run.TypedAnswer().Typed, []string{"k", "z"}; !slices.Equal(got, want) {
			t.Fatalf("typed keys are %v, want %v", got, want)
		}
		if run.Current().Keys != card.Keys || run.VisibleSide() != SideKeys {
			t.Fatalf("after a miss the drill should show the keys side of %q until the user moves on", card.Keys)
		}
		run.Advance()
	}

	for _, card := range testDeck(3) {
		if dealt[card.Keys] < 50 {
			t.Errorf("%q was dealt %d times in 300, want every card to keep coming at random however it was answered", card.Keys, dealt[card.Keys])
		}
	}
}

// flipsInEndlessMode fails the test unless the run's current card is answered
// the way every Endless Mode card was before Typed answers: by flipping it.
func flipsInEndlessMode(t *testing.T, run *EndlessRun, why string) {
	t.Helper()
	card := run.Current()
	if run.AnsweredByTyping() {
		t.Fatalf("%s: %q is answered by typing, want by flipping", why, card.Keys)
	}
	typeInto(run, "z")
	if answer := run.TypedAnswer(); len(answer.Typed) != 0 || answer.Outcome != OutcomePending || run.VisibleSide() != run.CurrentSide() {
		t.Fatalf("%s: typing a key on %q changed the card, want it left alone", why, card.Keys)
	}
	run.Flip()
	if !run.Flipped() || run.VisibleSide() != run.CurrentSide().other() {
		t.Fatalf("%s: %q did not flip", why, card.Keys)
	}
}

func TestInEndlessModeACardShownKeysSideFirstStillFlips(t *testing.T) {
	run := typedEndless(testDeck(5), FirstSideKeys)

	for range 20 {
		flipsInEndlessMode(t, run, "a card shown keys side first")
		run.Advance()
	}
}

func TestInEndlessModeACardWhoseKeysCannotBeTypedStillFlips(t *testing.T) {
	scroll := Card{Mode: ModeNormal, Description: "scroll up", Keys: "<ScrollWheelUp>"}

	flipsInEndlessMode(t, typedEndless(Deck{scroll}, FirstSideDescription), "a card naming a key vimcards does not know")
}

func TestAnEndlessRunThatDoesNotTakeTypedAnswersFlipsEveryCard(t *testing.T) {
	run := NewEndlessRun(testDeck(5), rand.NewPCG(1, 1), FirstSideDescription)

	flipsInEndlessMode(t, run, "a run that does not take Typed answers")
}

func TestInEndlessModeWithARandomFirstSideOnlyTheCardsDealtDescriptionFirstAreTyped(t *testing.T) {
	run := typedEndless(testDeck(5), FirstSideRandom)
	typed, flipped := 0, 0

	for range 200 {
		card := run.Current()
		descriptionFirst := run.CurrentSide() == SideDescription
		if run.AnsweredByTyping() != descriptionFirst {
			t.Fatalf("%q dealt %s side first: answered by typing is %v", card.Keys, run.CurrentSide(), run.AnsweredByTyping())
		}
		if descriptionFirst {
			typed++
			if got := typeInto(run, keyPresses(card.Keys)...); got != OutcomeGotIt {
				t.Fatalf("typing %q is %v, want got it", card.Keys, got)
			}
		} else {
			flipped++
			run.Flip()
		}
		run.Advance()
	}

	if typed < 50 || flipped < 50 {
		t.Errorf("want plenty of cards of both kinds, got %d typed and %d flipped", typed, flipped)
	}
}

func TestInEndlessModeACardAnsweredByTypingCannotBeFlipped(t *testing.T) {
	run := typedEndless(testDeck(5), FirstSideDescription)

	run.Flip()

	if run.Flipped() || run.VisibleSide() != SideDescription || !run.AnsweredByTyping() {
		t.Error("a card answered by typing was flipped")
	}
}

func TestACardAlreadyFlippedStaysFlippedWhenTheEndlessRunStartsTakingTypedAnswers(t *testing.T) {
	run := NewEndlessRun(testDeck(5), rand.NewPCG(1, 1), FirstSideDescription)
	run.Flip()

	run.TakeTypedAnswers()

	if run.AnsweredByTyping() || !run.Flipped() {
		t.Fatal("the card on show was already flipped and should stay that way")
	}
	run.Advance()
	if !run.AnsweredByTyping() {
		t.Error("the next card should be answered by typing")
	}
}
