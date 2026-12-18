package core

import (
	"maps"
	"slices"
	"testing"
)

func TestAPracticeRoundOfATypedDailyReviewIsTypedAndLeavesProgressUnchanged(t *testing.T) {
	r := typedReview(testDeck(40), Progress{}, day1)
	r.PullNextRation()
	typedThrough(t, r, "k3")
	before := r.Progress()
	todays := deckKeys(r.TodaysKeys())

	run := r.PracticeTodaysCards()
	missedOnce := map[string]bool{}
	var dealt []string
	for !run.Done() {
		card, _ := run.Current()
		if !run.AnsweredByTyping() || run.VisibleSide() != SideDescription {
			t.Fatalf("practice card %q must be dealt description side first for a Typed answer", card.Keys)
		}
		dealt = append(dealt, card.Keys)
		want, typed := OutcomeGotIt, keyPresses(card.Keys)
		if !missedOnce[card.Keys] {
			want, typed = OutcomeMissedIt, []string{"k", "z"}
			missedOnce[card.Keys] = true
		}
		if got := typeInto(run, typed...); got != want {
			t.Fatalf("typing %v for %q is %v, want %v", typed, card.Keys, got, want)
		}
		if run.VisibleSide() != SideKeys {
			t.Fatalf("after a Typed answer the practice round should show the keys side of %q", card.Keys)
		}
		run.Next()
		if len(dealt) > 10_000 {
			t.Fatal("practice round never ended")
		}
	}

	if len(dealt) != 2*len(todays) || run.Requeued() != len(todays) {
		t.Errorf("missing every card once dealt %d cards with %d re-queues, want %d and %d",
			len(dealt), run.Requeued(), 2*len(todays), len(todays))
	}
	if got := sorted(dealt[len(todays):]); !slices.Equal(got, sorted(todays)) {
		t.Errorf("the re-queued cards dealt were %v, want each of Today's keys once more: %v", got, sorted(todays))
	}
	if !maps.Equal(r.Progress(), before) {
		t.Errorf("a typed practice round changed Progress")
	}
	if !r.Done() || !slices.Equal(deckKeys(r.TodaysKeys()), todays) {
		t.Errorf("a typed practice round changed the review or Today's keys")
	}
}
