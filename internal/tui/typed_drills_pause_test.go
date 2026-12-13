package tui

import (
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

// untouched reports whether a Daily Review screen has graded nothing: no
// Progress saved or held, every card of the Ration still to get.
func untouched(m DailyReviewModel, saved *savedProgress) bool {
	return saved.saves == 0 && len(m.review.Progress()) == 0 && m.review.Remaining() == 3 && m.review.Requeued() == 0
}

func TestPausingADailyReviewGradesNothingAndLeavesProgressUnchanged(t *testing.T) {
	typing, saved := pulledDailyReview()

	paused := press(send(typing, "k"), "ctrl+c")

	if paused.quits() || !paused.showsPause() {
		t.Fatal("ctrl+c on the typing screen of a Daily Review should open the pause screen")
	}
	shows(t, paused.screen, "paused")
	hides(t, paused.screen, "k0")
	if !untouched(typing, saved) {
		t.Error("pausing a Daily Review graded the card or saved Progress")
	}

	for _, k := range []string{"enter", "ctrl+m"} {
		resumed, ok := send(paused.screen, k).(DailyReviewModel)
		if !ok || !onTypingScreen(resumed.review) || len(resumed.review.TypedAnswer().Typed) != 1 {
			t.Fatalf("%s on the pause screen should resume the card with the typed key kept", k)
		}
		shows(t, resumed, "card 0", "ctrl+c")
	}
	if !press(paused.screen, "q").quits() {
		t.Error("q on the pause screen should quit")
	}
	if !untouched(typing, saved) {
		t.Error("resuming or quitting from pause graded the card or saved Progress")
	}
}

func TestEscOnThePauseScreenLeavesADailyReviewWithProgressUnchanged(t *testing.T) {
	for _, k := range []string{"esc", "ctrl+["} {
		fromMenu, savedFromMenu := pulledDailyReview()
		fromMenu.parent = sampleMenu(core.ActivityDailyReview)
		if !press(send(fromMenu, "k", "ctrl+c"), k).showsMenu() {
			t.Errorf("%s on the pause screen of a Daily Review started from the menu should return to the menu", k)
		}

		direct, savedDirect := pulledDailyReview()
		if !press(send(direct, "k", "ctrl+c"), k).quits() {
			t.Errorf("%s on the pause screen of a Daily Review launched directly should quit", k)
		}

		if !untouched(fromMenu, savedFromMenu) || !untouched(direct, savedDirect) {
			t.Errorf("leaving a Daily Review from pause with %s graded the card or saved Progress", k)
		}
	}
}

func TestFOnThePauseScreenFlipsADailyReviewCardToBeSelfGraded(t *testing.T) {
	flipped := func() (DailyReviewModel, *savedProgress) {
		typing, saved := pulledDailyReview()
		return send(typing, "k", "ctrl+c", "f").(DailyReviewModel), saved
	}

	card, saved := flipped()
	if !card.review.Flipped() || !untouched(card, saved) {
		t.Fatal("f on the pause screen should flip the card and grade nothing")
	}
	shows(t, card, "k0", "got it", "missed it")
	hides(t, card, "you typed", "type the keys")

	gotIt, saved := flipped()
	gotIt = send(gotIt, "y").(DailyReviewModel)
	if got := saved.last[k0]; saved.saves != 1 || got.Box != 2 || gotIt.review.Remaining() != 2 {
		t.Errorf("y on the flipped card: %d saves left k0 at %+v, want one save with k0 in Box 2", saved.saves, got)
	}

	missedIt, saved := flipped()
	missedIt = send(missedIt, "n").(DailyReviewModel)
	if got := saved.last[k0]; saved.saves != 1 || got.Box != 1 || missedIt.review.Requeued() != 1 {
		t.Errorf("n on the flipped card: %d saves left k0 at %+v, want one save with k0 in Box 1 and the card re-queued", saved.saves, got)
	}
	if !onTypingScreen(missedIt.review) {
		t.Error("the next card should be answered by typing")
	}
}

func TestHelpOfADailyReviewCoversTypedAnswersFromPauseAndFromTheAnswerScreen(t *testing.T) {
	typing, _ := pulledDailyReview()
	answer, _ := pulledDailyReview()
	helps := map[string]Screen{
		"opened from pause":             send(typing, "ctrl+c", "?"),
		"opened from the answer screen": send(answer, "z", "?"),
	}
	for name, help := range helps {
		t.Run(name, func(t *testing.T) {
			shows(t, help, "Daily Review", "type the keys", "ctrl+c", "pause", "<C-[>", "flip the card", "toggle this help")
		})
	}
}

func TestEscOnThePauseScreenOfAPracticeRoundReturnsToTodaysKeys(t *testing.T) {
	for _, k := range []string{"esc", "ctrl+["} {
		todaysKeys, saves := todaysKeysScreen(t, nil)
		practice := send(todaysKeys, practiseTodaysKeysKey).(Model)

		paused := press(send(practice, "k"), "ctrl+c")
		if !paused.showsPause() {
			t.Fatal("ctrl+c on the typing screen of a practice round should open the pause screen")
		}

		back, ok := send(paused.screen, k).(DailyReviewModel)
		if !ok || !back.review.Done() {
			t.Errorf("%s on the pause screen of a practice round should return to Today's keys", k)
		}
		if !ungraded(practice.run) || *saves != 0 {
			t.Errorf("leaving a practice round from pause with %s graded the card or saved Progress", k)
		}
	}
}

func TestFOnThePauseScreenFlipsAPracticeCardToBeSelfGradedWithProgressUntouched(t *testing.T) {
	todaysKeys, saves := todaysKeysScreen(t, nil)
	practice := send(todaysKeys, practiseTodaysKeysKey)

	flipped := send(practice, "k", "ctrl+c", "f").(Model)
	if !flipped.run.Flipped() || !ungraded(flipped.run) {
		t.Fatal("f on the pause screen should flip the practice card and grade nothing")
	}

	missedIt := send(flipped, "n").(Model)
	if missedIt.run.Requeued() != 1 || !onTypingScreen(missedIt.run) || *saves != 0 {
		t.Error("n should re-queue the flipped practice card and save no Progress")
	}
}

func TestPausingEndlessModeResumesFlipsOrLeaves(t *testing.T) {
	typing := func() EndlessModel {
		return send(endlessScreen(core.FirstSideDescription, findFiles), " ", "f").(EndlessModel)
	}

	paused := press(typing(), "ctrl+c")
	if paused.quits() || !paused.showsPause() {
		t.Fatal("ctrl+c on the typing screen of Endless Mode should open the pause screen")
	}
	shows(t, paused.screen, "paused")

	resumed, ok := send(paused.screen, "enter").(EndlessModel)
	if !ok || !onTypingScreen(resumed.run) {
		t.Fatal("enter on the pause screen should resume the typing screen")
	}
	shows(t, resumed, "Find files", "<Space>f", "ctrl+c")
	if got := send(resumed, "f").(EndlessModel).run.TypedAnswer().Outcome; got != core.OutcomeGotIt {
		t.Errorf("the last key of <leader>ff after resuming is %v, want got it: the keys typed before the pause count", got)
	}

	flipped := send(typing(), "ctrl+c", "f").(EndlessModel)
	if !flipped.run.Flipped() {
		t.Fatal("f on the pause screen should flip the card")
	}
	shows(t, flipped, "<leader>ff", "next card")
	hides(t, flipped, "you typed", "got it", "missed it")
	if next := send(flipped, " ").(EndlessModel); !onTypingScreen(next.run) {
		t.Error("space on the flipped card should deal the next card for a Typed answer")
	}

	if !press(send(typing(), "ctrl+c"), "q").quits() {
		t.Error("q on the pause screen should quit")
	}
	for _, k := range []string{"esc", "ctrl+["} {
		fromMenu := typing()
		fromMenu.parent = sampleMenu(core.ActivityEndless)
		if !press(send(fromMenu, "ctrl+c"), k).showsMenu() {
			t.Errorf("%s on the pause screen of Endless Mode started from the menu should return to the menu", k)
		}
		if !press(send(typing(), "ctrl+c"), k).quits() {
			t.Errorf("%s on the pause screen of Endless Mode launched directly should quit", k)
		}
	}
}

func TestThePauseScreenSpeaksOfGradingOnlyInADrillThatGrades(t *testing.T) {
	review, _ := pulledDailyReview()
	todaysKeys, _ := todaysKeysScreen(t, nil)
	graded := map[string]Screen{
		"a Deck Run":       send(typedDeckRun(findFiles), "ctrl+c"),
		"a Daily Review":   send(review, "ctrl+c"),
		"a practice round": send(todaysKeys, practiseTodaysKeysKey, "ctrl+c"),
	}
	for name, paused := range graded {
		t.Run(name, func(t *testing.T) {
			shows(t, paused, "paused", "this card is not graded", "flip this card and grade it yourself")
		})
	}

	endless := send(endlessScreen(core.FirstSideDescription, findFiles), "ctrl+c")
	shows(t, endless, "paused", "resume this card", "flip this card", "leave the drill")
	hides(t, endless, "grade")
}

func TestHelpOfEndlessModeCoversTypedAnswersFromPauseAndFromTheAnswerScreen(t *testing.T) {
	helps := map[string]Screen{
		"opened from pause":             send(endlessScreen(core.FirstSideDescription, findFiles), "ctrl+c", "?"),
		"opened from the answer screen": send(endlessScreen(core.FirstSideDescription, findFiles), "z", "?"),
	}
	for name, help := range helps {
		t.Run(name, func(t *testing.T) {
			shows(t, help, "Endless Mode", "type the keys", "ctrl+c", "pause", "<C-[>", "flip, then next card", "toggle this help")
		})
	}
}
