package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/chfourie/vimcards/internal/core"
)

func (o outcome) showsPause() bool {
	_, ok := o.screen.(pauseScreen)
	return ok
}

// typingFromMenu is a Deck Run started from the menu, on the typing screen
// of its first card.
func typingFromMenu() Model {
	return send(sampleMenu(core.ActivityDeckRun), "enter").(Model)
}

// ungraded reports whether run still has every card to get and none
// re-queued.
func ungraded(run *core.DeckRun) bool {
	_, total := run.Progress()
	return run.Remaining() == total && run.Requeued() == 0
}

func TestCtrlCOnTheTypingScreenPausesAndGradesNothing(t *testing.T) {
	typing := send(typedDeckRun(findFiles), " ", "f").(Model)

	paused := press(typing, "ctrl+c")

	if paused.quits() || !paused.showsPause() {
		t.Fatalf("ctrl+c on the typing screen should open the pause screen")
	}
	shows(t, paused.screen, "paused")
	if answer := typing.run.TypedAnswer(); answer.Outcome != core.OutcomePending || len(answer.Typed) != 2 {
		t.Errorf("pausing changed the Typed answer to %+v", answer)
	}
	if !ungraded(typing.run) {
		t.Error("pausing graded the card")
	}
}

func TestQOnThePauseScreenQuitsWithoutGrading(t *testing.T) {
	typing := typingFromMenu()

	if !press(send(typing, "ctrl+c"), "q").quits() {
		t.Error("q on the pause screen should quit")
	}
	if !ungraded(typing.run) {
		t.Error("quitting from pause graded the card")
	}
}

func TestEnterOnThePauseScreenResumesTheCardWithTheTypedKeysKept(t *testing.T) {
	for _, k := range []string{"enter", "ctrl+m"} {
		paused := send(typedDeckRun(findFiles), " ", "f", "ctrl+c")

		resumed, ok := send(paused, k).(Model)
		if !ok || !onTypingScreen(resumed.run) {
			t.Fatalf("%s on the pause screen should resume the typing screen", k)
		}
		shows(t, resumed, "Find files", "<Space>f")

		if got := send(resumed, "f").(Model).run.TypedAnswer().Outcome; got != core.OutcomeGotIt {
			t.Errorf("after %s the last key of <leader>ff is %v, want got it: the keys typed before the pause count", k, got)
		}
	}
}

func TestFOnThePauseScreenFlipsTheCardToBeSelfGraded(t *testing.T) {
	flipped := func() Model {
		return send(typedDeckRun(findFiles), " ", "f", "ctrl+c", "f").(Model)
	}

	card := flipped()
	if !card.run.Flipped() || !ungraded(card.run) {
		t.Fatal("f on the pause screen should flip the card and grade nothing")
	}
	shows(t, card, "<leader>ff", "got it", "missed it")
	hides(t, card, "you typed")

	if gotIt := send(flipped(), "y").(Model); !gotIt.run.Done() {
		t.Error("y should Self-grade the flipped card as got it")
	}
	missedIt := send(flipped(), "n").(Model)
	if missedIt.run.Requeued() != 1 || !onTypingScreen(missedIt.run) {
		t.Error("n should re-queue the flipped card, to be answered by typing on its next showing")
	}
}

func TestEscOnThePauseScreenLeavesTheDrillWithoutGrading(t *testing.T) {
	for _, k := range []string{"esc", "ctrl+["} {
		fromMenu := typingFromMenu()
		if !press(send(fromMenu, "d", "ctrl+c"), k).showsMenu() {
			t.Errorf("%s on the pause screen of a Deck Run started from the menu should return to the menu", k)
		}

		direct := typedDeckRun(findFiles)
		if !press(send(direct, " ", "ctrl+c"), k).quits() {
			t.Errorf("%s on the pause screen of a Deck Run launched directly should quit", k)
		}

		if !ungraded(fromMenu.run) || !ungraded(direct.run) {
			t.Errorf("leaving from pause with %s graded the card", k)
		}
	}
}

func TestQuestionMarkOnThePauseScreenOpensHelpWhichClosesBackToThePause(t *testing.T) {
	for _, closing := range []string{"?", "esc", "ctrl+[", "q", " ", "enter", "ctrl+m"} {
		typing := send(typedDeckRun(findFiles), " ", "f").(Model)

		help := press(send(typing, "ctrl+c"), "?")
		if !help.showsHelp() {
			t.Fatal("? on the pause screen should open help")
		}
		shows(t, help.screen, "toggle this help")

		closed := press(help.screen, closing)
		if closed.quits() || !closed.showsPause() || closed.showsHelp() {
			t.Fatalf("%s on help opened from pause should close it back to the pause screen", closing)
		}
		shows(t, closed.screen, "paused")

		resumed := send(closed.screen, "enter").(Model)
		if answer := resumed.run.TypedAnswer(); answer.Outcome != core.OutcomePending || len(answer.Typed) != 2 || !ungraded(resumed.run) {
			t.Errorf("help opened from pause and closed with %s changed the Typed answer to %+v", closing, answer)
		}
	}
}

func TestKeysThatAreNotPauseControlsLeaveTheCardPausedAndUngraded(t *testing.T) {
	for _, k := range []string{"y", "n", " ", "d", "z", "tab", "backspace"} {
		typing := send(typedDeckRun(findFiles), " ").(Model)

		o := press(send(typing, "ctrl+c"), k)

		if o.quits() || !o.showsPause() || o.showsHelp() {
			t.Errorf("%s on the pause screen should do nothing", k)
		}
		if answer := typing.run.TypedAnswer(); answer.Outcome != core.OutcomePending || len(answer.Typed) != 1 || !ungraded(typing.run) {
			t.Errorf("%s on the pause screen changed the Typed answer to %+v", k, answer)
		}
	}
}

func TestThePauseScreenFillsTheWindowAndAResizeWhilePausedReachesTheDrill(t *testing.T) {
	typing, _ := typedDeckRun(findFiles).Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	paused := send(typing, "ctrl+c")
	if got := lipgloss.Height(paused.View()); got != 30 {
		t.Errorf("the pause screen is %d lines tall in a 30-line window", got)
	}

	paused, _ = paused.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if got := lipgloss.Height(paused.View()); got != 40 {
		t.Errorf("the pause screen is %d lines tall after the window grew to 40 lines", got)
	}
	if got := lipgloss.Height(send(paused, "?").View()); got != 40 {
		t.Errorf("help opened from pause is %d lines tall in a 40-line window", got)
	}
	if resumed := send(paused, "enter").(Model); resumed.width != 120 || resumed.height != 40 {
		t.Errorf("the resumed drill thinks the window is %dx%d, want 120x40", resumed.width, resumed.height)
	}
}

func TestThePauseScreenNamesItsKeysWithoutGivingTheAnswerAway(t *testing.T) {
	paused := send(typedDeckRun(findFiles), " ", "ctrl+c")

	shows(t, paused, "paused", "enter", "resume this card", "flip this card", "esc", "leave the drill", "quit vimcards", "help", "not graded")
	hides(t, paused, "<leader>ff", "<leader><Space>")
}

func TestTheTypingScreenSaysHowToPause(t *testing.T) {
	typing := typedDeckRun(findFiles)

	shows(t, typing, "ctrl+c", "pause")
	hides(t, typing, "quit")

	answerScreen := send(typing, "x")
	hides(t, answerScreen, "ctrl+c", "pause")
}

func TestCtrlCStillQuitsOnceTheTypedAnswerIsNoLongerPending(t *testing.T) {
	notPending := map[string]Screen{
		"a card flipped from the pause screen": send(typedDeckRun(findFiles), "ctrl+c", "f"),
		"the answer screen after a resume":     send(typedDeckRun(findFiles), "ctrl+c", "enter", "x"),
	}
	for name, screen := range notPending {
		if o := press(screen, "ctrl+c"); !o.quits() || o.showsPause() {
			t.Errorf("ctrl+c on %s should quit as before", name)
		}
	}
}
