package core

import (
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// typedDrill is any drill that takes Typed answers.
type typedDrill interface {
	TypedAnswer() TypedAnswer
	TypeKey(key string) Outcome
}

// typeInto types keys, each one key press in card notation, as the answer to
// the drill's current card and reports where the answer stands.
func typeInto(drill typedDrill, keys ...string) Outcome {
	outcome := drill.TypedAnswer().Outcome
	for _, key := range keys {
		outcome = drill.TypeKey(key)
	}
	return outcome
}

// keyPresses spells the keys of a test card, which are plain characters, as
// the key presses that type them.
func keyPresses(keys string) []string { return strings.Split(keys, "") }

// typedReview is a Daily Review of deck on today that takes Typed answers.
func typedReview(deck Deck, progress Progress, today Date) *DailyReview {
	r := NewDailyReview(deck, progress, today, testRation, rand.NewPCG(1, 2))
	r.TakeTypedAnswers()
	return r
}

// typedThrough drives a whole Daily Review by typing, as review does by
// Self-grade: every card dealt is answered with its keys, except that the
// cards named in missFirst get a wrong key the first time they are dealt.
func typedThrough(t *testing.T, r *DailyReview, missFirst ...string) []answer {
	t.Helper()
	toMiss := map[string]bool{}
	for _, keys := range missFirst {
		toMiss[keys] = true
	}
	var dealt []answer
	for !r.Done() {
		card, _ := r.Current()
		if !r.AnsweredByTyping() || r.VisibleSide() != SideDescription {
			t.Fatalf("card %q must be dealt description side first for a Typed answer", card.Keys)
		}
		dealt = append(dealt, answer{keys: card.Keys, isNew: r.CurrentIsNew()})
		want, typed := OutcomeGotIt, keyPresses(card.Keys)
		if toMiss[card.Keys] {
			want, typed = OutcomeMissedIt, []string{"z"}
			delete(toMiss, card.Keys)
		}
		if got := typeInto(r, typed...); got != want {
			t.Fatalf("typing %v for %q is %v, want %v", typed, card.Keys, got, want)
		}
		r.Next()
		if len(dealt) > 10_000 {
			t.Fatal("review never ended")
		}
	}
	return dealt
}

func TestInADailyReviewATypedGotItMovesTheCardUpABox(t *testing.T) {
	progress := Progress{identity("k0"): {Box: 3, Due: march(5), Introduced: march(1)}}
	r := typedReview(testDeck(1), progress, march(5))

	if !r.AnsweredByTyping() {
		t.Fatal("a Daily Review that takes Typed answers should have its cards answered by typing")
	}
	if got := typeInto(r, "k"); got != OutcomePending {
		t.Fatalf("after the k of k0 the answer is %v, want pending", got)
	}
	if got := typeInto(r, "0"); got != OutcomeGotIt {
		t.Fatalf("after k0 the answer is %v, want got it", got)
	}

	assertProgress(t, r.Progress(), "k0", CardProgress{Box: 4, Due: march(13), Introduced: march(1)})
	if card, ok := r.Current(); !ok || card.Keys != "k0" || r.VisibleSide() != SideKeys {
		t.Fatal("after a Typed answer the review should show the card's keys side until the user moves on")
	}

	r.Next()
	if !r.Done() || r.Requeued() != 0 {
		t.Errorf("after moving on from the only card, got: done=%v requeued=%d, want the review done with no re-queue",
			r.Done(), r.Requeued())
	}
}

func TestInADailyReviewATypedMissReturnsTheCardToBoxOneAndRequeuesIt(t *testing.T) {
	deck := testDeck(2)
	progress := Progress{
		identity("k0"): {Box: 4, Due: march(10), Introduced: march(1)},
		identity("k1"): {Box: 2, Due: march(10), Introduced: march(1)},
	}
	r := typedReview(deck, progress, march(10))
	missed, _ := r.Current()
	other := deck[0]
	if missed.Keys == other.Keys {
		other = deck[1]
	}

	if got := typeInto(r, "k", "z"); got != OutcomeMissedIt {
		t.Fatalf("typing kz for %s is %v, want missed it", missed.Keys, got)
	}

	assertProgress(t, r.Progress(), missed.Keys, CardProgress{Box: 1, Due: march(11), Introduced: march(1)})
	if card, _ := r.Current(); card.Keys != missed.Keys || r.VisibleSide() != SideKeys {
		t.Fatalf("after a miss the review should show the keys side of %q until the user moves on", missed.Keys)
	}

	r.Next()
	if card, _ := r.Current(); card.Keys != other.Keys || r.VisibleSide() != SideDescription || !r.AnsweredByTyping() {
		t.Fatalf("moving on should deal %q description side first for a Typed answer", other.Keys)
	}
	if r.Remaining() != 2 || r.Requeued() != 1 {
		t.Errorf("after a miss Remaining() = %d and Requeued() = %d, want 2 and 1", r.Remaining(), r.Requeued())
	}

	typeInto(r, keyPresses(other.Keys)...)
	r.Next()
	if card, _ := r.Current(); card.Keys != missed.Keys || !r.AnsweredByTyping() {
		t.Fatalf("the missed card %q should come back at the end for another Typed answer", missed.Keys)
	}
	typeInto(r, keyPresses(missed.Keys)...)
	r.Next()
	if !r.Done() {
		t.Error("the review should be done once the missed card has been got")
	}
}

func TestOnlyTheFirstTypedAnswerOfTheDayChangesProgress(t *testing.T) {
	progress := Progress{identity("k0"): {Box: 3, Due: march(5), Introduced: march(1)}}
	r := typedReview(testDeck(2), progress, march(5))

	typeInto(r, "z")
	afterFirstAnswer := r.Progress()
	r.Next()
	typeInto(r, "z")
	r.Next()
	typeInto(r, "k", "0")
	if got := r.Progress(); !maps.Equal(got, afterFirstAnswer) {
		t.Errorf("Progress after the re-queued card was typed again = %+v, want it unchanged from %+v", got, afterFirstAnswer)
	}
	r.Next()

	r.PullNextRation()
	typeInto(r, "z")
	afterNewAnswer := r.Progress()
	r.Next()
	typeInto(r, "k", "1")
	r.Next()
	if got := r.Progress(); !maps.Equal(got, afterNewAnswer) {
		t.Errorf("Progress after a re-queued New card was got = %+v, want it unchanged from %+v", got, afterNewAnswer)
	}
	assertProgress(t, r.Progress(), "k0", CardProgress{Box: 1, Due: march(6), Introduced: march(1)})
	assertProgress(t, r.Progress(), "k1", CardProgress{Box: 1, Due: march(6), Introduced: march(5)})
	if !r.Done() || r.Requeued() != 3 {
		t.Errorf("done=%v with %d re-queues, want the review done after 3 re-queues", r.Done(), r.Requeued())
	}
}

func TestLeavingADailyReviewWithATypedAnswerPendingLeavesTheCardAsItWas(t *testing.T) {
	deck := testDeck(3)
	progress := Progress{identity("k0"): {Box: 3, Due: march(5), Introduced: march(1)}}
	r := typedReview(deck, progress, march(5))

	if got := typeInto(r, "k"); got != OutcomePending {
		t.Fatalf("after the k of k0 the answer is %v, want pending", got)
	}
	if got := r.Progress(); !maps.Equal(got, progress) {
		t.Errorf("Progress with the answer to a Due card pending = %+v, want it unchanged from %+v", got, progress)
	}

	typeInto(r, "0")
	r.Next()
	answered := r.Progress()
	r.PullNextRation()
	if got := typeInto(r, "k"); got != OutcomePending {
		t.Fatalf("after the k of a New card the answer is %v, want pending", got)
	}
	if got := r.Progress(); !maps.Equal(got, answered) {
		t.Errorf("Progress with the answer to a New card pending = %+v, want it unchanged from %+v", got, answered)
	}
	if got := r.TodaysKeys(); len(got) != 0 {
		t.Errorf("Today's keys with the answer to a New card pending = %v, want none introduced yet", deckKeys(got))
	}

	later := typedReview(deck, r.Progress(), march(5))
	later.PullNextRation()
	if got, want := keysOf(typedThrough(t, later)), []string{"k1", "k2"}; !slices.Equal(got, want) {
		t.Errorf("after leaving with an answer pending the next pull dealt %v, want the same New cards %v", got, want)
	}
}

func TestAPulledRationIsAnsweredByTypingAndItsCardsCountAsIntroducedTodayOnceGraded(t *testing.T) {
	deck := testDeck(40)
	r := typedReview(deck, Progress{}, day1)
	if !r.Done() || r.AnsweredByTyping() {
		t.Fatal("a first Daily Review should have no card to answer before any pull")
	}

	r.PullNextRation()

	if card, _ := r.Current(); card.Keys != "k0" || !r.CurrentIsNew() || !r.AnsweredByTyping() {
		t.Fatalf("the first card of a pulled Ration should be the New card k0, answered by typing")
	}
	typeInto(r, "k", "0")
	if got, want := deckKeys(r.TodaysKeys()), []string{"k0"}; !slices.Equal(got, want) {
		t.Errorf("Today's keys once k0 is graded = %v, want %v", got, want)
	}
	r.Next()

	dealt := typedThrough(t, r, "k3")

	wantDealt := append(deckKeys(deck[1:testRation]), "k3")
	if !slices.Equal(keysOf(dealt), wantDealt) {
		t.Errorf("the rest of the Ration dealt %v, want %v", keysOf(dealt), wantDealt)
	}
	for _, a := range dealt {
		if !a.isNew {
			t.Errorf("card %q of the pulled Ration should be marked New", a.keys)
		}
	}
	if got, want := deckKeys(r.TodaysKeys()), deckKeys(deck[:testRation]); !slices.Equal(got, want) {
		t.Errorf("Today's keys after the Ration = %v, want the whole Ration %v", got, want)
	}
	assertProgress(t, r.Progress(), "k0", CardProgress{Box: 2, Due: march(3), Introduced: march(1)})
	assertProgress(t, r.Progress(), "k3", CardProgress{Box: 1, Due: march(2), Introduced: march(1)})
	if got := len(r.Progress()); got != testRation {
		t.Errorf("%d cards have Progress, want the %d of the Ration", got, testRation)
	}
}

func TestTypedAnswersScheduleCardsExactlyAsTheMatchingSelfGradesDo(t *testing.T) {
	deck := testDeck(12)
	const ration = 5
	days := []struct {
		today     Date
		missFirst []string
		pull      bool
	}{
		{march(1), []string{"k1", "k3"}, true},
		{march(2), []string{"k1", "k7"}, true},
		{march(3), []string{"k0"}, false},
	}

	selfGradedProgress, typedProgress := Progress{}, Progress{}
	for _, day := range days {
		selfGraded := NewDailyReview(deck, selfGradedProgress, day.today, ration, rand.NewPCG(1, 2))
		typed := NewDailyReview(deck, typedProgress, day.today, ration, rand.NewPCG(1, 2))
		typed.TakeTypedAnswers()

		wantDealt, gotDealt := review(t, selfGraded, day.missFirst...), typedThrough(t, typed, day.missFirst...)
		if day.pull {
			selfGraded.PullNextRation()
			typed.PullNextRation()
			wantDealt = append(wantDealt, review(t, selfGraded, day.missFirst...)...)
			gotDealt = append(gotDealt, typedThrough(t, typed, day.missFirst...)...)
		}

		if !slices.Equal(gotDealt, wantDealt) {
			t.Errorf("on %v typing dealt %v, want what Self-grade dealt: %v", day.today, gotDealt, wantDealt)
		}
		if typed.Requeued() != selfGraded.Requeued() {
			t.Errorf("on %v typing re-queued %d cards, Self-grade %d", day.today, typed.Requeued(), selfGraded.Requeued())
		}
		if got, want := deckKeys(typed.TodaysKeys()), deckKeys(selfGraded.TodaysKeys()); !slices.Equal(got, want) {
			t.Errorf("on %v Today's keys after typing = %v, after Self-grade = %v", day.today, got, want)
		}
		selfGradedProgress, typedProgress = selfGraded.Progress(), typed.Progress()
		if !maps.Equal(typedProgress, selfGradedProgress) {
			t.Fatalf("on %v Progress after typing = %+v, after the same Self-grades = %+v", day.today, typedProgress, selfGradedProgress)
		}
	}

	assertProgress(t, typedProgress, "k0", CardProgress{Box: 1, Due: march(4), Introduced: march(1)})
	assertProgress(t, typedProgress, "k1", CardProgress{Box: 2, Due: march(5), Introduced: march(1)})
	assertProgress(t, typedProgress, "k2", CardProgress{Box: 3, Due: march(7), Introduced: march(1)})
	assertProgress(t, typedProgress, "k7", CardProgress{Box: 2, Due: march(5), Introduced: march(2)})
}

func TestInADailyReviewACardAnsweredByTypingCannotBeFlippedOrSelfGraded(t *testing.T) {
	progress := Progress{identity("k0"): {Box: 3, Due: march(5), Introduced: march(1)}}
	r := typedReview(testDeck(1), progress, march(5))

	r.Flip()
	tookEffect := r.Grade(true)

	if tookEffect || r.Flipped() || r.Done() || r.VisibleSide() != SideDescription {
		t.Error("a card answered by typing was flipped or Self-graded")
	}
	if got := r.Progress(); !maps.Equal(got, progress) {
		t.Errorf("Progress = %+v, want it unchanged from %+v", got, progress)
	}
}

func TestInADailyReviewACardWhoseKeysCannotBeTypedStillFlips(t *testing.T) {
	scroll := Card{Mode: ModeNormal, Description: "scroll up", Keys: "<ScrollWheelUp>"}
	deck := Deck{scroll, normal("dd")}
	r := typedReview(deck, Progress{}, day1)
	r.PullNextRation()

	if card, _ := r.Current(); card.Keys != scroll.Keys || r.AnsweredByTyping() {
		t.Fatalf("%q cannot be typed and should be answered by flipping", scroll.Keys)
	}
	if got := typeInto(r, "z"); got != OutcomePending || len(r.TypedAnswer().Typed) != 0 || len(r.Progress()) != 0 {
		t.Fatal("typing a key on a card that is flipped changed it, want it left alone")
	}
	r.Next()
	r.Flip()
	if card, _ := r.Current(); card.Keys != scroll.Keys || !r.Flipped() || r.VisibleSide() != SideKeys {
		t.Fatalf("%q did not flip", scroll.Keys)
	}
	if !r.Grade(true) {
		t.Fatalf("%q was not Self-graded", scroll.Keys)
	}
	assertProgress(t, r.Progress(), scroll.Keys, CardProgress{Box: 2, Due: march(3), Introduced: march(1)})

	if card, _ := r.Current(); card.Keys != "dd" || !r.AnsweredByTyping() || r.VisibleSide() != SideDescription {
		t.Error("the next card, dd, should be answered by typing")
	}
}

func TestACardAlreadyFlippedStaysFlippedWhenTheReviewStartsTakingTypedAnswers(t *testing.T) {
	progress := dueProgress(testDeck(2), 2, march(5))
	r := NewDailyReview(testDeck(2), progress, march(5), testRation, rand.NewPCG(1, 2))
	r.Flip()

	r.TakeTypedAnswers()

	if r.AnsweredByTyping() || !r.Flipped() {
		t.Fatal("the card on show was already flipped and should stay that way")
	}
	r.Grade(true)
	if !r.AnsweredByTyping() {
		t.Error("the next card should be answered by typing")
	}
}
