package core

import (
	"math/rand/v2"
	"testing"
)

func TestARunSaysWhetherItTakesTypedAnswers(t *testing.T) {
	run := NewDeckRun(Deck{normal("f{char}")}, rand.NewPCG(1, 2), FirstSideDescription)
	if run.TakesTypedAnswers() {
		t.Error("a run takes no Typed answers until it is told to")
	}

	run.TakeTypedAnswers()
	if !run.TakesTypedAnswers() {
		t.Error("a run told to take Typed answers should say it takes them, on a card that is flipped too")
	}
}
