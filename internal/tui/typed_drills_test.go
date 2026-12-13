package tui

import (
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

var (
	practiceDay = core.NewDate(2026, 3, 1)
	k0          = core.Identity{Mode: core.ModeNormal, Keys: "k0"}
)

// savedProgress is the Progress a Daily Review screen has written, as its
// save function received it.
type savedProgress struct {
	saves int
	last  core.Progress
}

func (s *savedProgress) save(progress core.Progress) error {
	s.saves++
	s.last = progress
	return nil
}

// pulledDailyReview is a Daily Review screen showing k0, the first New card
// of a pulled Ration of 3, with the Progress it saves.
func pulledDailyReview() (DailyReviewModel, *savedProgress) {
	saved := &savedProgress{}
	review := core.NewDailyReview(practiceDeck(), core.Progress{}, practiceDay, 3, core.AnswerType, rand.NewPCG(1, 2))
	m := NewDailyReview(review, saved.save)
	return send(m, pullNextRationKey).(DailyReviewModel), saved
}

func TestADailyReviewCardIsAnsweredOnTheTypingScreenThenShownOnTheAnswerScreen(t *testing.T) {
	typing, saved := pulledDailyReview()
	shows(t, typing, "Daily Review", "card 0", "type the keys", "new card", "3 remaining")
	hides(t, typing, "k0", "flip")

	typing = send(typing, "k").(DailyReviewModel)
	shows(t, typing, "card 0", "k")
	hides(t, typing, "k0", "type the keys", "got it", "missed it")
	if saved.saves != 0 {
		t.Errorf("Progress was saved %d times with the Typed answer still pending, want never", saved.saves)
	}

	answer := send(typing, "0").(DailyReviewModel)
	shows(t, answer, "got it", "you typed", "k0", "space/enter", "new card", "3 remaining")
	hides(t, answer, "missed it", "card 0", "flip")
	if got := saved.last[k0]; saved.saves != 1 || got.Box != 2 || got.Introduced != practiceDay {
		t.Errorf("after the Typed answer %d saves left k0 at %+v, want one save with k0 in Box 2 introduced today", saved.saves, got)
	}

	next := send(answer, " ").(DailyReviewModel)
	shows(t, next, "card 1", "type the keys", "2 remaining")
	if !onTypingScreen(next.review) {
		t.Error("moving on should deal the next card for a Typed answer")
	}
}

func TestATypedMissInADailyReviewIsSavedBeforeTheUserLeavesTheAnswerScreen(t *testing.T) {
	for _, leave := range []string{"q", "esc", "ctrl+[", "ctrl+c"} {
		typing, saved := pulledDailyReview()

		answer := send(typing, "k", "z")
		shows(t, answer, "missed it", "you typed", "kz", "k0")

		if !press(answer, leave).quits() {
			t.Errorf("%s on the answer screen of a Daily Review launched directly should quit", leave)
		}
		if got := saved.last[k0]; saved.saves != 1 || got.Box != 1 || got.Introduced != practiceDay {
			t.Errorf("leaving with %s after a typed miss: %d saves left k0 at %+v, want one save with k0 in Box 1 introduced today",
				leave, saved.saves, got)
		}
	}
}

func TestOnlyTheKeyThatDecidesATypedAnswerSavesProgress(t *testing.T) {
	typing, saved := pulledDailyReview()

	answer := send(typing, "k", "z", "z", "y", "n")
	if saved.saves != 1 {
		t.Errorf("Progress was saved %d times, want once: keys pressed on the answer screen grade nothing", saved.saves)
	}

	send(answer, " ")
	if saved.saves != 1 {
		t.Errorf("moving on saved Progress again (%d saves), want the outcome to have been saved already", saved.saves)
	}
}

func TestADailyReviewWarnsWhenATypedAnswerCannotBeSaved(t *testing.T) {
	review := core.NewDailyReview(practiceDeck(), core.Progress{}, practiceDay, 3, core.AnswerType, rand.NewPCG(1, 2))
	m := NewDailyReview(review, func(core.Progress) error { return errors.New("disk full") })

	answer := send(m, pullNextRationKey, "k", "0")

	shows(t, answer, "got it", "could not save progress: disk full")
}

func TestADailyReviewCardThatCannotBeTypedStillFlipsAndIsSelfGraded(t *testing.T) {
	scroll := core.Card{Mode: core.ModeNormal, Description: "Scroll up", Keys: "<ScrollWheelUp>"}
	saved := &savedProgress{}
	review := core.NewDailyReview(core.Deck{scroll, findFiles}, core.Progress{}, practiceDay, 3, core.AnswerType, rand.NewPCG(1, 2))
	flipping := send(NewDailyReview(review, saved.save), pullNextRationKey)
	shows(t, flipping, "Scroll up", "flip")
	hides(t, flipping, "type the keys")

	flipped := send(flipping, "z", " ")
	shows(t, flipped, "<ScrollWheelUp>", "got it", "missed it")
	hides(t, flipped, "you typed")

	next := send(flipped, "y").(DailyReviewModel)
	if got := saved.last[scroll.Identity()]; saved.saves != 1 || got.Box != 2 {
		t.Errorf("after y, %d saves left the flipped card at %+v, want one save with it in Box 2", saved.saves, got)
	}
	shows(t, next, "Find files", "type the keys")
	if !onTypingScreen(next.review) {
		t.Error("the next card can be typed and should be answered by typing")
	}
}

func TestADailyReviewOpenedDirectlyTakesTypedAnswers(t *testing.T) {
	saved := &savedProgress{}
	dailyIO := DailyReviewIO{
		Today: func() core.Date { return core.NewDate(2026, 3, 5) },
		LoadProgress: func() (core.Progress, error) {
			return core.Progress{k0: {Box: 3, Due: core.NewDate(2026, 3, 5), Introduced: practiceDay}}, nil
		},
		SaveProgress: saved.save,
	}

	m, err := StartDailyReview(practiceDeck(), dailyIO, 3, core.AnswerType, rand.NewPCG(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	shows(t, m, "card 0", "type the keys")

	answer := send(m, "k", "0")
	shows(t, answer, "got it", "k0")
	if got := saved.last[k0]; got.Box != 4 || got.Due != core.NewDate(2026, 3, 13) {
		t.Errorf("a typed got it left the Due card at %+v, want Box 4 due 13 March", got)
	}
}

func TestCtrlOpenBracketAnswersAnEscCardInADailyReview(t *testing.T) {
	leaveInsertMode := core.Card{Mode: core.ModeInsert, Description: "Leave insert mode", Keys: "<Esc>"}
	menu := sampleMenu(core.ActivityDailyReview)

	for _, k := range []string{"esc", "ctrl+["} {
		review := core.NewDailyReview(core.Deck{leaveInsertMode}, core.Progress{}, practiceDay, 3, core.AnswerType, rand.NewPCG(1, 2))
		m := NewDailyReview(review, func(core.Progress) error { return nil })
		m.parent = menu

		gotIt := press(send(m, pullNextRationKey), k)
		if got := review.TypedAnswer().Outcome; got != core.OutcomeGotIt || gotIt.showsMenu() {
			t.Fatalf("%s on an <Esc> card is %v, want got it", k, got)
		}
		if !press(gotIt.screen, k).showsMenu() {
			t.Errorf("%s on the answer screen should go back to the menu", k)
		}
	}
}

func TestAPracticeRoundIsAnsweredOnTheTypingScreenThenShownOnTheAnswerScreen(t *testing.T) {
	todaysKeys, saves := todaysKeysScreen(t, nil)

	typing := send(todaysKeys, practiseTodaysKeysKey).(Model)
	card, _ := typing.run.Current()
	shows(t, typing, "Practice · Today's keys", card.Description, "type the keys")
	hides(t, typing, card.Keys, "flip")

	missed := send(typing, "k", "z")
	shows(t, missed, "missed it", "you typed", "kz", card.Keys, "space/enter")

	requeued := send(missed, " ").(Model)
	shows(t, requeued, "1 re-queued", "type the keys")
	if !onTypingScreen(requeued.run) {
		t.Error("moving on should deal the next practice card for a Typed answer")
	}
	if *saves != 0 {
		t.Errorf("a typed practice round saved Progress %d times, want never", *saves)
	}
}

// endlessScreen is the Endless Mode screen over cards, each dealt on
// firstSide.
func endlessScreen(firstSide core.FirstSide, cards ...core.Card) EndlessModel {
	return NewEndless(core.NewEndlessRun(core.Deck(cards), rand.NewPCG(1, 2), firstSide, core.AnswerType))
}

func TestAnEndlessModeCardIsAnsweredOnTheTypingScreenThenShownOnTheAnswerScreen(t *testing.T) {
	typing := endlessScreen(core.FirstSideDescription, findFiles)
	shows(t, typing, "Endless Mode", "Find files", "type the keys")
	hides(t, typing, "<leader>ff", "flip")

	typing = send(typing, " ", "f").(EndlessModel)
	shows(t, typing, "Find files", "<Space>f")
	hides(t, typing, "<leader>ff", "got it", "missed it")

	gotIt := send(typing, "f")
	shows(t, gotIt, "got it", "<Space>ff", "<leader>ff", "<leader><Space>", "space/enter")
	hides(t, gotIt, "missed it", "Find files")

	for _, moveOn := range []string{" ", "enter", "ctrl+m"} {
		missedIt := send(endlessScreen(core.FirstSideDescription, findFiles), " ", "f", "g")
		shows(t, missedIt, "missed it", "<Space>fg", "<leader>ff", "<leader><Space>", "space/enter")
		hides(t, missedIt, "got it", "Find files")

		next := send(missedIt, moveOn).(EndlessModel)
		shows(t, next, "Find files", "type the keys")
		hides(t, next, "missed it", "<leader>ff")
		if !onTypingScreen(next.run) {
			t.Errorf("%s on the answer screen should deal the next card for a Typed answer", moveOn)
		}
	}
}

func TestAnEndlessModeCardShownKeysSideFirstStillFlips(t *testing.T) {
	flipping := endlessScreen(core.FirstSideKeys, findFiles)
	shows(t, flipping, "<leader>ff", "flip")
	hides(t, flipping, "type the keys", "Find files")

	flipped := send(flipping, "z", " ").(EndlessModel)
	if !flipped.run.Flipped() {
		t.Fatal("space should flip a card shown keys side first")
	}
	shows(t, flipped, "Find files", "next card")
	hides(t, flipped, "you typed", "got it", "missed it")

	if next := send(flipped, " ").(EndlessModel); next.run.Flipped() {
		t.Error("space on a flipped card should deal the next card")
	}
}
