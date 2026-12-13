package core

import (
	"maps"
	"math/rand/v2"
	"testing"
)

func TestParseAnswer(t *testing.T) {
	for _, s := range []string{"type", "flip"} {
		if got, err := ParseAnswer(s); err != nil || got != Answer(s) {
			t.Errorf("ParseAnswer(%q) = %v, %v; want %v, nil", s, got, err, s)
		}
	}
	for _, s := range []string{"", "bogus", "Type"} {
		if _, err := ParseAnswer(s); err == nil {
			t.Errorf("ParseAnswer(%q) should error", s)
		}
	}
}

func TestTheDefaultAnswerIsType(t *testing.T) {
	if DefaultAnswer != AnswerType {
		t.Errorf("the default Answer is %q, want %q", DefaultAnswer, AnswerType)
	}
}

// typedCards names which cards of a drill are answered by typing.
type typedCards string

const (
	noCard                     typedCards = "no card"
	everyCard                  typedCards = "every card"
	cardsDealtDescriptionFirst typedCards = "the cards dealt description side first"
)

func (c typedCards) includes(dealtOn Side) bool {
	switch c {
	case everyCard:
		return true
	case cardsDealtDescriptionFirst:
		return dealtOn == SideDescription
	default:
		return false
	}
}

var typedCardsOfADrill = []struct {
	answer    Answer
	firstSide FirstSide
	typed     typedCards
}{
	{AnswerType, FirstSideDescription, everyCard},
	{AnswerType, FirstSideKeys, noCard},
	{AnswerType, FirstSideRandom, cardsDealtDescriptionFirst},
	{AnswerFlip, FirstSideDescription, noCard},
	{AnswerFlip, FirstSideKeys, noCard},
	{AnswerFlip, FirstSideRandom, noCard},
}

// sidesDealt counts the cards a drill dealt on each side.
type sidesDealt map[Side]int

func (d sidesDealt) assertBoth(t *testing.T, firstSide FirstSide) {
	t.Helper()
	if firstSide == FirstSideRandom && (d[SideDescription] == 0 || d[SideKeys] == 0) {
		t.Errorf("setup: a random First side should deal cards on both sides, got %v", d)
	}
}

func TestTheAnswerSettingAndFirstSideDecideWhichDeckRunCardsAreTyped(t *testing.T) {
	for _, tt := range typedCardsOfADrill {
		run := NewDeckRun(testDeck(40), rand.NewPCG(3, 4), tt.firstSide, tt.answer)
		dealt := sidesDealt{}

		for !run.Done() {
			card, _ := run.Current()
			dealt[run.CurrentSide()]++
			if got, want := run.AnsweredByTyping(), tt.typed.includes(run.CurrentSide()); got != want {
				t.Fatalf("Answer %s, First side %s: %q dealt %s side first is answered by typing: %v, want %s typed",
					tt.answer, tt.firstSide, card.Keys, run.CurrentSide(), got, tt.typed)
			}
			if run.AnsweredByTyping() {
				typeInto(run, keyPresses(card.Keys)...)
				run.Next()
			} else {
				run.Flip()
				run.Grade(true)
			}
		}
		dealt.assertBoth(t, tt.firstSide)
	}
}

func TestTheAnswerSettingAndFirstSideDecideWhichEndlessModeCardsAreTyped(t *testing.T) {
	for _, tt := range typedCardsOfADrill {
		run := NewEndlessRun(testDeck(5), rand.NewPCG(1, 1), tt.firstSide, tt.answer)
		dealt := sidesDealt{}

		for range 100 {
			card := run.Current()
			dealt[run.CurrentSide()]++
			if got, want := run.AnsweredByTyping(), tt.typed.includes(run.CurrentSide()); got != want {
				t.Fatalf("Answer %s, First side %s: %q dealt %s side first is answered by typing: %v, want %s typed",
					tt.answer, tt.firstSide, card.Keys, run.CurrentSide(), got, tt.typed)
			}
			if run.AnsweredByTyping() {
				typeInto(run, keyPresses(card.Keys)...)
			} else {
				run.Flip()
			}
			run.Advance()
		}
		dealt.assertBoth(t, tt.firstSide)
	}
}

var typedCardsOfADailyReview = []struct {
	answer Answer
	typed  typedCards
}{
	{AnswerType, everyCard},
	{AnswerFlip, noCard},
}

// answerEitherWay answers a Daily Review's current card the way it asks to
// be answered: got it, unless miss says to miss it.
func answerEitherWay(r *DailyReview, miss bool) {
	card, _ := r.Current()
	if !r.AnsweredByTyping() {
		r.Flip()
		r.Grade(!miss)
		return
	}
	if miss {
		typeInto(r, "z")
	} else {
		typeInto(r, keyPresses(card.Keys)...)
	}
	r.Next()
}

func TestTheAnswerSettingDecidesWhetherADailyReviewsCardsAreTyped(t *testing.T) {
	deck := testDeck(8)
	due := dueProgress(deck, 3, march(5))

	for _, tt := range typedCardsOfADailyReview {
		r := NewDailyReview(deck, due, march(5), 4, tt.answer, rand.NewPCG(1, 2))
		missed := map[string]bool{}
		dealt := 0

		answerAll := func(stage string) {
			for !r.Done() {
				card, _ := r.Current()
				dealt++
				if got, want := r.AnsweredByTyping(), tt.typed.includes(SideDescription); got != want {
					t.Fatalf("Answer %s: %q, %s, is answered by typing: %v, want %s typed",
						tt.answer, card.Keys, stage, got, tt.typed)
				}
				answerEitherWay(r, !missed[card.Keys])
				missed[card.Keys] = true
			}
		}
		answerAll("a Due card or its re-queue")
		r.PullNextRation()
		answerAll("a New card of a pulled Ration or its re-queue")

		if want := 2 * (3 + 4); dealt != want {
			t.Errorf("setup: Answer %s dealt %d cards, want %d: 3 Due and 4 New, each missed once", tt.answer, dealt, want)
		}
	}
}

func TestAPracticeRoundAnswersItsCardsTheWayItsDailyReviewDoes(t *testing.T) {
	for _, tt := range typedCardsOfADailyReview {
		r := NewDailyReview(testDeck(8), Progress{}, day1, 4, tt.answer, rand.NewPCG(1, 2))
		r.PullNextRation()
		for !r.Done() {
			answerEitherWay(r, false)
		}
		before := r.Progress()

		run := r.PracticeTodaysKeys()
		dealt := 0
		for !run.Done() {
			card, _ := run.Current()
			dealt++
			if got, want := run.AnsweredByTyping(), tt.typed.includes(run.CurrentSide()); got != want {
				t.Fatalf("Answer %s: practice card %q is answered by typing: %v, want %s typed",
					tt.answer, card.Keys, got, tt.typed)
			}
			if run.AnsweredByTyping() {
				typeInto(run, keyPresses(card.Keys)...)
				run.Next()
			} else {
				run.Flip()
				run.Grade(true)
			}
		}

		if dealt != 4 {
			t.Errorf("setup: Answer %s practised %d cards, want the 4 of Today's keys", tt.answer, dealt)
		}
		if !maps.Equal(r.Progress(), before) {
			t.Errorf("Answer %s: a practice round changed Progress", tt.answer)
		}
	}
}

func TestADrillSaysWhetherItTakesTypedAnswers(t *testing.T) {
	keysFirstDeck := Deck{normal("f{char}")}
	for answer, want := range map[Answer]bool{AnswerType: true, AnswerFlip: false} {
		if got := NewDeckRun(keysFirstDeck, rand.NewPCG(1, 2), FirstSideKeys, answer).TakesTypedAnswers(); got != want {
			t.Errorf("a Deck Run with Answer %s takes Typed answers: %v, want %v whatever the current card", answer, got, want)
		}
		if got := NewEndlessRun(keysFirstDeck, rand.NewPCG(1, 2), FirstSideKeys, answer).TakesTypedAnswers(); got != want {
			t.Errorf("Endless Mode with Answer %s takes Typed answers: %v, want %v whatever the current card", answer, got, want)
		}
		if got := NewDailyReview(keysFirstDeck, Progress{}, day1, 1, answer, rand.NewPCG(1, 2)).TakesTypedAnswers(); got != want {
			t.Errorf("a Daily Review with Answer %s takes Typed answers: %v, want %v before any card is dealt", answer, got, want)
		}
	}
}
