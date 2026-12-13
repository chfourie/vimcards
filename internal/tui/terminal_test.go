package tui

import (
	"math/rand/v2"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/chfourie/vimcards/internal/core"
)

// jumpForward is a card whose keys only a terminal with the kitty keyboard
// protocol reports.
var jumpForward = core.Card{
	Mode:        core.ModeNormal,
	Description: "Jump forward in the jump list",
	Keys:        "<C-i>",
	Categories:  []string{"jumps"},
}

var ctrlI = tea.KeyPressMsg{Code: 'i', Mod: tea.ModCtrl}

// kittyAnswer is what a terminal with the kitty keyboard protocol answers
// when the program asks, a moment after the first screen is up. A terminal
// without the protocol never answers.
var kittyAnswer = tea.KeyboardEnhancementsMsg{Flags: 1}

// running is the program showing first, after each of msgs in turn.
func running(first Screen, msgs ...tea.Msg) app {
	return after(newApp(first), msgs...)
}

// after is program once it has taken each of msgs in turn.
func after(program app, msgs ...tea.Msg) app {
	var model tea.Model = program
	for _, msg := range msgs {
		model, _ = model.Update(msg)
	}
	return model.(app)
}

// drillsOpenedByAFlag builds each drill the way a launch that bypasses the
// menu does, before the program starts, its first card being jumpForward.
func drillsOpenedByAFlag() map[string]Screen {
	deck := core.Deck{jumpForward}
	due := core.Progress{jumpForward.Identity(): {Box: 1, Due: practiceDay}}
	save := func(core.Progress) error { return nil }
	return map[string]Screen{
		"a Deck Run":     New(core.NewDeckRun(deck, rand.NewPCG(1, 2), core.FirstSideDescription, core.AnswerType)),
		"Endless Mode":   NewEndless(core.NewEndlessRun(deck, rand.NewPCG(1, 2), core.FirstSideDescription, core.AnswerType)),
		"a Daily Review": NewDailyReview(core.NewDailyReview(deck, due, practiceDay, 5, core.AnswerType, rand.NewPCG(1, 2)), save),
	}
}

func TestTheFirstCardOfADrillOpenedByAFlagIsFlippedInATerminalThatNeverAnswers(t *testing.T) {
	for name, drill := range drillsOpenedByAFlag() {
		classic := running(drill, tea.WindowSizeMsg{Width: 100, Height: 30})

		shows(t, classic.screen, "Jump forward", "space/enter", "flip")
		hides(t, classic.screen, "type the keys")

		flipped := after(classic, key(" "))
		shows(t, flipped.screen, "<C-i>")
		hides(t, flipped.screen, "you typed")
		if name != "Endless Mode" {
			shows(t, flipped.screen, "got it", "missed it")
		}
	}
}

func TestTheFirstCardOfADrillOpenedByAFlagIsTypedOnceTheTerminalAnswersThatItHasTheProtocol(t *testing.T) {
	for name, drill := range drillsOpenedByAFlag() {
		shows(t, newApp(drill).screen, "flip")

		kitty := running(drill, tea.WindowSizeMsg{Width: 100, Height: 30}, kittyAnswer)
		shows(t, kitty.screen, "Jump forward", "type the keys")
		hides(t, kitty.screen, "flip", "<C-i>")

		answered := after(kitty, ctrlI)
		shows(t, answered.screen, "got it", "you typed", "<C-i>")
		if t.Failed() {
			t.Fatalf("%s: the first card was not answered by typing", name)
		}
	}
}

func TestACardAlreadyFlippedWhenTheTerminalAnswersStaysFlipped(t *testing.T) {
	for name, drill := range drillsOpenedByAFlag() {
		flipped := running(drill, key(" "), kittyAnswer)

		shows(t, flipped.screen, "<C-i>")
		hides(t, flipped.screen, "type the keys", "you typed")
		if t.Failed() {
			t.Fatalf("%s: the flipped card did not stay flipped", name)
		}
	}
}

// protocolMenu is the setup menu over a Deck of jumpForward alone, with the
// Daily Review startable and nothing reviewed yet.
func protocolMenu(activity core.Activity) SetupModel {
	dailyIO := DailyReviewIO{
		Today:        func() core.Date { return practiceDay },
		LoadProgress: func() (core.Progress, error) { return core.Progress{}, nil },
		SaveProgress: func(core.Progress) error { return nil },
	}
	return NewSetup(core.Deck{jumpForward}, rand.NewPCG(1, 2), activity, core.FirstSideDescription, core.LayoutFlat, nil, nil).
		WithDailyReview(dailyIO, 5, nil)
}

// toFirstCard is the key presses that start each drill from the menu and
// bring up its first card.
var toFirstCard = map[core.Activity][]tea.Msg{
	core.ActivityDeckRun:     {key("enter")},
	core.ActivityEndless:     {key("enter")},
	core.ActivityDailyReview: {key("enter"), key(pullNextRationKey)},
}

func TestADrillStartedFromTheMenuGoesByWhatTheTerminalAnswered(t *testing.T) {
	for activity, start := range toFirstCard {
		kitty := after(running(protocolMenu(activity), kittyAnswer), start...)
		shows(t, kitty.screen, "Jump forward", "type the keys")
		hides(t, kitty.screen, "flip")
		shows(t, after(kitty, ctrlI).screen, "got it", "you typed")

		classic := after(running(protocolMenu(activity)), start...)
		shows(t, classic.screen, "Jump forward", "flip")
		hides(t, classic.screen, "type the keys")

		refused := after(running(protocolMenu(activity), tea.KeyboardEnhancementsMsg{Flags: 0}), start...)
		shows(t, refused.screen, "Jump forward", "flip")
		hides(t, refused.screen, "type the keys")

		if t.Failed() {
			t.Fatalf("%s did not go by the terminal", activity)
		}
	}
}

func TestAPracticeRoundGoesByWhatTheTerminalAnswered(t *testing.T) {
	toPractice := []tea.Msg{key("enter"), key(pullNextRationKey), key(" "), key("y"), key(practiseTodaysKeysKey)}

	classic := after(running(protocolMenu(core.ActivityDailyReview)), toPractice...)
	shows(t, classic.screen, "Practice", "Jump forward", "flip")
	hides(t, classic.screen, "type the keys")

	toPractice = []tea.Msg{key("enter"), key(pullNextRationKey), ctrlI, key(" "), key(practiseTodaysKeysKey)}
	kitty := after(running(protocolMenu(core.ActivityDailyReview), kittyAnswer), toPractice...)
	shows(t, kitty.screen, "Practice", "Jump forward", "type the keys")
	hides(t, kitty.screen, "flip")
}

func TestATerminalThatAnswersWhileATypedAnswerIsPausedIsStillHeard(t *testing.T) {
	deleteLine := core.Card{Mode: core.ModeNormal, Description: "Delete a line", Keys: "dd"}
	run := core.NewDeckRun(core.Deck{jumpForward, deleteLine}, rand.NewPCG(1, 2), core.FirstSideDescription, core.AnswerType)
	if first, _ := run.Current(); first.Keys != "dd" {
		t.Fatalf("setup: the run deals %s first, want dd", first.Keys)
	}

	paused := running(New(run), key("ctrl+c"), kittyAnswer)
	if _, ok := paused.screen.(pauseScreen); !ok {
		t.Fatalf("setup: ctrl+c gave %T, want the pause screen", paused.screen)
	}

	next := after(paused, key("enter"), key("d"), key("d"), key(" "))
	shows(t, next.screen, "Jump forward", "type the keys")
	hides(t, next.screen, "flip")
}
