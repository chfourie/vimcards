package tui

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/chfourie/vimcards/internal/core"
)

func practiceDeck() core.Deck {
	deck := make(core.Deck, 6)
	for i := range deck {
		deck[i] = core.Card{Mode: core.ModeNormal, Description: fmt.Sprintf("card %d", i), Keys: fmt.Sprintf("k%d", i)}
	}
	return deck
}

// todaysKeysScreen is a Daily Review on its Today's keys screen after meeting
// a Ration of 3 New cards by typing their keys, counting how often it saves
// Progress.
func todaysKeysScreen(t *testing.T, parent Screen) (DailyReviewModel, *int) {
	t.Helper()
	review := core.NewDailyReview(practiceDeck(), core.Progress{}, core.NewDate(2026, 3, 1), 3, core.AnswerType, rand.NewPCG(1, 2))
	saves := 0
	m := NewDailyReview(review, func(core.Progress) error { saves++; return nil })
	m.parent = parent
	m = send(m, pullNextRationKey).(DailyReviewModel)
	for !review.Done() {
		card, _ := review.Current()
		m = send(m, strings.Split(card.Keys, "")...).(DailyReviewModel)
		m = send(m, " ").(DailyReviewModel)
	}
	saves = 0
	return m, &saves
}

func TestPractisingTodaysKeysReturnsToTodaysKeysAndSavesNothing(t *testing.T) {
	m, saves := todaysKeysScreen(t, nil)

	practice, ok := send(m, practiseTodaysKeysKey).(Model)
	if !ok {
		t.Fatalf("r on Today's keys did not start a practice round")
	}
	if !strings.Contains(practice.View(), "Practice · Today's keys") {
		t.Errorf("practice header missing:\n%s", practice.View())
	}

	back, ok := send(answered(practice), "esc").(DailyReviewModel)
	if !ok || !back.review.Done() {
		t.Fatalf("esc from practice did not return to Today's keys")
	}

	var after Screen = send(back, practiseTodaysKeysKey)
	for range 3 {
		after = send(answered(after), " ")
	}
	after = typedThrough(t, after)
	if _, ok := send(after, "enter").(DailyReviewModel); !ok {
		t.Fatalf("enter after a finished practice round did not return to Today's keys")
	}
	if *saves != 0 {
		t.Errorf("practice saved Progress %d times, want never", *saves)
	}
}

func TestQuittingFromPractice(t *testing.T) {
	m, _ := todaysKeysScreen(t, sampleRef(nil))
	practice := answered(send(m, practiseTodaysKeysKey))
	if _, cmd := practice.Update(key("q")); cmd == nil || cmd() != tea.Quit() {
		t.Fatalf("q in practice did not quit")
	}
}

func TestPracticeIsNotOfferedBeforeAnyNewCardWasMet(t *testing.T) {
	review := core.NewDailyReview(practiceDeck(), core.Progress{}, core.NewDate(2026, 3, 1), 3, core.AnswerType, rand.NewPCG(1, 2))
	m := NewDailyReview(review, func(core.Progress) error { return nil })

	if _, ok := send(m, practiseTodaysKeysKey).(DailyReviewModel); !ok {
		t.Errorf("r started practice with no cards introduced today")
	}
	if strings.Contains(m.View(), "practise") {
		t.Errorf("practice offered with no cards introduced today:\n%s", m.View())
	}
}
