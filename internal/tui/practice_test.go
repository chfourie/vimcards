package tui

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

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
// a Ration of 3 New cards, counting how often it saves Progress.
func todaysKeysScreen(t *testing.T, parent tea.Model) (DailyReviewModel, *int) {
	t.Helper()
	review := core.NewDailyReview(practiceDeck(), core.Progress{}, core.NewDate(2026, 3, 1), 3, rand.NewPCG(1, 2))
	saves := 0
	m := NewDailyReview(review, func(core.Progress) error { saves++; return nil })
	m.parent = parent
	m = send(m, pullNextRationKey).(DailyReviewModel)
	for !review.Done() {
		m = send(m, " ", "y").(DailyReviewModel)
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

	back, ok := send(practice, "esc").(DailyReviewModel)
	if !ok || !back.review.Done() {
		t.Fatalf("esc from practice did not return to Today's keys")
	}

	var after tea.Model = send(back, practiseTodaysKeysKey)
	for range 3 {
		after = send(after, " ", "n", " ", "y")
	}
	for !after.(Model).run.Done() {
		after = send(after, " ", "y")
	}
	if _, ok := send(after, "enter").(DailyReviewModel); !ok {
		t.Fatalf("enter after a finished practice round did not return to Today's keys")
	}
	if *saves != 0 {
		t.Errorf("practice saved Progress %d times, want never", *saves)
	}
}

func TestQuittingFromPractice(t *testing.T) {
	m, _ := todaysKeysScreen(t, sampleRef(nil))
	practice := send(m, practiseTodaysKeysKey)
	if _, cmd := practice.Update(key("q")); cmd == nil || cmd() != tea.Quit() {
		t.Fatalf("q in practice did not quit")
	}
}

func TestPracticeIsNotOfferedBeforeAnyNewCardWasMet(t *testing.T) {
	review := core.NewDailyReview(practiceDeck(), core.Progress{}, core.NewDate(2026, 3, 1), 3, rand.NewPCG(1, 2))
	m := NewDailyReview(review, func(core.Progress) error { return nil })

	if _, ok := send(m, practiseTodaysKeysKey).(DailyReviewModel); !ok {
		t.Errorf("r started practice with no cards introduced today")
	}
	if strings.Contains(m.View(), "practise") {
		t.Errorf("practice offered with no cards introduced today:\n%s", m.View())
	}
}
