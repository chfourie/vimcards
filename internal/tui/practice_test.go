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

	practice, ok := send(m, practiseTodaysCardsKey).(Model)
	if !ok {
		t.Fatalf("r on Today's keys did not start a practice round")
	}
	if !strings.Contains(practice.View(), "Practice · Today's cards") {
		t.Errorf("practice header missing:\n%s", practice.View())
	}

	back, ok := send(answered(practice), "esc").(DailyReviewModel)
	if !ok || !back.review.Done() {
		t.Fatalf("esc from practice did not return to Today's keys")
	}

	var after Screen = send(back, practiseTodaysCardsKey)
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
	practice := answered(send(m, practiseTodaysCardsKey))
	if _, cmd := practice.Update(key("q")); cmd == nil || cmd() != tea.Quit() {
		t.Fatalf("q in practice did not quit")
	}
}

func TestPracticeIsNotOfferedBeforeAnyNewCardWasMet(t *testing.T) {
	review := core.NewDailyReview(practiceDeck(), core.Progress{}, core.NewDate(2026, 3, 1), 3, core.AnswerType, rand.NewPCG(1, 2))
	m := NewDailyReview(review, func(core.Progress) error { return nil })

	if _, ok := send(m, practiseTodaysCardsKey).(DailyReviewModel); !ok {
		t.Errorf("r started practice with no cards introduced today")
	}
	if strings.Contains(m.View(), "practise") {
		t.Errorf("practice offered with no cards introduced today:\n%s", m.View())
	}
}

func TestADayWithOnlyDueCardsReviewedOffersToPractiseThem(t *testing.T) {
	deck := practiceDeck()
	today := core.NewDate(2026, 3, 2)
	progress := core.Progress{}
	for _, card := range deck[:3] {
		progress[card.Identity()] = core.CardProgress{Box: 1, Due: today, Introduced: core.NewDate(2026, 3, 1)}
	}
	review := core.NewDailyReview(deck, progress, today, 3, core.AnswerType, rand.NewPCG(1, 2))
	saves := 0
	m := NewDailyReview(review, func(core.Progress) error { saves++; return nil })
	for !review.Done() {
		card, _ := review.Current()
		m = send(m, strings.Split(card.Keys, "")...).(DailyReviewModel)
		m = send(m, " ").(DailyReviewModel)
	}
	saves = 0

	shows(t, m, "0 introduced today", "3 Due cards reviewed", "practise")
	if help := send(m, "?").View(); !strings.Contains(help, "practise today's cards again") {
		t.Errorf("help does not offer practice:\n%s", help)
	}

	practice, ok := send(m, practiseTodaysCardsKey).(Model)
	if !ok {
		t.Fatalf("r did not start a practice round over the Due cards reviewed today")
	}
	shows(t, practice, "Practice · Today's cards")
	if got := practice.run.Remaining(); got != 3 {
		t.Errorf("practice holds %d cards, want the 3 Due cards reviewed today", got)
	}
	if _, ok := send(answered(practice), "esc").(DailyReviewModel); !ok {
		t.Errorf("esc from practice did not return to Today's keys")
	}
	if saves != 0 {
		t.Errorf("practice saved Progress %d times, want never", saves)
	}
}

func TestOneDueCardReviewedIsCountedInTheSingular(t *testing.T) {
	deck := practiceDeck()
	today := core.NewDate(2026, 3, 2)
	progress := core.Progress{deck[0].Identity(): {Box: 1, Due: today, Introduced: core.NewDate(2026, 3, 1)}}
	review := core.NewDailyReview(deck, progress, today, 3, core.AnswerFlip, rand.NewPCG(1, 2))
	m := send(NewDailyReview(review, func(core.Progress) error { return nil }), " ", "y")

	shows(t, m, "1 Due card reviewed")
	if strings.Contains(m.View(), "1 Due cards") {
		t.Errorf("one card counted in the plural:\n%s", m.View())
	}
}

func TestADayWithOnlyNewCardsMentionsNoDueCardsReviewed(t *testing.T) {
	m, _ := todaysKeysScreen(t, nil)

	shows(t, m, "3 introduced today")
	if strings.Contains(m.View(), "reviewed") {
		t.Errorf("a day with no Due cards reviewed still counts them:\n%s", m.View())
	}
}
