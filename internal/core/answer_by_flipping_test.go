package core

import (
	"math/rand/v2"
	"testing"
)

func TestAPendingTypedAnswerCanBeSwitchedToFlippingAndSelfGraded(t *testing.T) {
	run := typedRun(normal("dd"))
	typeKeys(run, "d")

	run.AnswerByFlipping()

	if run.AnsweredByTyping() {
		t.Fatal("the card should no longer be answered by typing")
	}
	if card, ok := run.Current(); !ok || card.Keys != "dd" || run.Flipped() || run.VisibleSide() != SideDescription {
		t.Fatal("switching to flipping should leave the same card on show, description side up")
	}
	if run.Requeued() != 0 || run.Remaining() != 1 {
		t.Fatalf("switching to flipping graded the card: %d re-queued, %d remaining", run.Requeued(), run.Remaining())
	}

	run.Flip()
	if !run.Flipped() || run.VisibleSide() != SideKeys {
		t.Fatal("the card should flip to its keys side")
	}
	run.Grade(true)
	if !run.Done() {
		t.Error("the flipped card should be Self-graded")
	}
}

func TestATypedAnswerThatHasReachedItsOutcomeCannotBeSwitchedToFlipping(t *testing.T) {
	for _, keys := range [][]string{{"d", "w"}, {"d", "d"}} {
		run := typedRun(normal("dd"))
		outcome := typeKeys(run, keys...)

		run.AnswerByFlipping()
		run.Flip()

		if !run.AnsweredByTyping() || run.Flipped() || run.TypedAnswer().Outcome != outcome {
			t.Errorf("an answer that was %v was switched to flipping, want it to stand", outcome)
		}
	}
}

func TestACardSwitchedToFlippingIsTypedAgainTheNextTimeItIsDealt(t *testing.T) {
	run := typedRun(normal("dd"))
	run.AnswerByFlipping()
	run.Flip()

	run.Grade(false)

	if run.Requeued() != 1 || !run.AnsweredByTyping() {
		t.Fatal("the missed card should come back answered by typing")
	}
	if got := typeKeys(run, "d", "d"); got != OutcomeGotIt {
		t.Errorf("typing dd on the second showing is %v, want got it", got)
	}
}

func TestSwitchingToFlippingChangesNothingWhereNoTypedAnswerIsPending(t *testing.T) {
	flipped := NewDeckRun(Deck{normal("dd")}, rand.NewPCG(1, 2), FirstSideKeys, AnswerFlip)
	flipped.Flip()
	flipped.AnswerByFlipping()
	if !flipped.Flipped() || flipped.AnsweredByTyping() {
		t.Error("a flipped card should stay flipped")
	}

	done := typedRun(normal("dd"))
	typeKeys(done, "d", "d")
	done.Next()
	done.AnswerByFlipping()
	if !done.Done() || done.AnsweredByTyping() {
		t.Error("a finished run should stay finished")
	}
}
