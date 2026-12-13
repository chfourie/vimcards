package core

import (
	"math/rand/v2"
	"testing"
)

func TestAPendingTypedAnswerCanBeGivenUpForAFlipOfTheCardAndSelfGraded(t *testing.T) {
	run := typedRun(normal("dd"))
	typeKeys(run, "d")

	run.FlipInstead()

	if run.AnsweredByTyping() || len(run.TypedAnswer().Typed) != 0 {
		t.Fatal("the card should no longer be answered by typing, the key typed dropped")
	}
	if card, ok := run.Current(); !ok || card.Keys != "dd" || !run.Flipped() || run.VisibleSide() != SideKeys {
		t.Fatal("flipping instead should leave the same card on show, flipped to its keys side")
	}
	if run.Requeued() != 0 || run.Remaining() != 1 {
		t.Fatalf("flipping instead graded the card: %d re-queued, %d remaining", run.Requeued(), run.Remaining())
	}

	run.Grade(true)
	if !run.Done() {
		t.Error("the flipped card should be Self-graded")
	}
}

func TestATypedAnswerThatHasReachedItsOutcomeCannotBeGivenUpForAFlip(t *testing.T) {
	for _, keys := range [][]string{{"d", "w"}, {"d", "d"}} {
		run := typedRun(normal("dd"))
		outcome := typeKeys(run, keys...)

		run.FlipInstead()

		if !run.AnsweredByTyping() || run.Flipped() || run.TypedAnswer().Outcome != outcome {
			t.Errorf("an answer that was %v was given up for a flip, want it to stand", outcome)
		}
	}
}

func TestACardFlippedInsteadIsTypedAgainTheNextTimeItIsDealt(t *testing.T) {
	run := typedRun(normal("dd"))
	run.FlipInstead()

	run.Grade(false)

	if run.Requeued() != 1 || !run.AnsweredByTyping() {
		t.Fatal("the missed card should come back answered by typing")
	}
	if got := typeKeys(run, "d", "d"); got != OutcomeGotIt {
		t.Errorf("typing dd on the second showing is %v, want got it", got)
	}
}

func TestFlippingInsteadChangesNothingWhereNoCardIsLeftToFlip(t *testing.T) {
	flipped := NewDeckRun(Deck{normal("dd")}, rand.NewPCG(1, 2), FirstSideKeys, AnswerFlip)
	flipped.Flip()
	flipped.FlipInstead()
	if !flipped.Flipped() || flipped.AnsweredByTyping() {
		t.Error("a flipped card should stay flipped")
	}

	done := typedRun(normal("dd"))
	typeKeys(done, "d", "d")
	done.Next()
	done.FlipInstead()
	if !done.Done() || done.AnsweredByTyping() {
		t.Error("a finished run should stay finished")
	}
}
