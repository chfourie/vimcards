package tui

import (
	"math/rand/v2"
	"strings"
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

// silence is the terminal having had its time to answer and said nothing:
// what tells the program it lacks the kitty keyboard protocol.
var silence = terminalSilentMsg{}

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

// fallbackMenu is the setup menu over a Deck of four cards in two
// categories, each holding one card whose keys need the kitty keyboard
// protocol, with the cursor on its first category, editing.
func fallbackMenu(activity core.Activity, answer core.Answer) SetupModel {
	deck := core.Deck{
		{Mode: core.ModeNormal, Description: "next word", Keys: "w", Categories: []string{"jumps"}},
		jumpForward,
		{Mode: core.ModeNormal, Description: "delete a line", Keys: "dd", Categories: []string{"editing"}},
		{Mode: core.ModeNormal, Description: "move the line down", Keys: "<A-j>", Categories: []string{"editing"}},
	}
	menu := NewSetup(deck, rand.NewPCG(1, 2), activity, core.FirstSideDescription, core.LayoutFlat, nil, nil).
		WithAnswer(answer, nil)
	return send(menu, "j", "j", "j", "j").(SetupModel)
}

const flipNote = "flip in this terminal"

// dealing is fallbackMenu with the First side row moved on from description
// to first.
func dealing(menu SetupModel, first core.FirstSide) Screen {
	toFirstSideRow := []string{"k", "k", "k"}
	switch first {
	case core.FirstSideKeys:
		return send(menu, append(toFirstSideRow, "l")...)
	case core.FirstSideRandom:
		return send(menu, append(toFirstSideRow, "l", "l")...)
	}
	return menu
}

func TestTheMenusFlipCountGoesByTheSideTheSelectedActivityDealsFirst(t *testing.T) {
	for _, activity := range []core.Activity{core.ActivityDeckRun, core.ActivityEndless} {
		keysFirst := running(dealing(fallbackMenu(activity, core.AnswerType), core.FirstSideKeys), silence)
		if row := answerRow(t, keysFirst.screen); strings.Contains(row, flipNote) {
			t.Errorf("%s keys side first types no card, so none falls back, got %q", activity, row)
		}

		random := running(dealing(fallbackMenu(activity, core.AnswerType), core.FirstSideRandom), silence)
		if row := answerRow(t, random.screen); !strings.Contains(row, "2 cards will "+flipNote) {
			t.Errorf("%s with a random First side: the Answer row should say 2 cards will flip, got %q", activity, row)
		}
	}

	review := running(dealing(fallbackMenu(core.ActivityDailyReview, core.AnswerType), core.FirstSideKeys), silence)
	if row := answerRow(t, review.screen); !strings.Contains(row, "2 cards will "+flipNote) {
		t.Errorf("the Daily Review always deals description side first: the Answer row should say 2 cards will flip, got %q", row)
	}
}

func TestTheMenusFlipCountIncludesTheCardsNoTerminalCanType(t *testing.T) {
	deck := core.Deck{
		{Mode: core.ModeNormal, Description: "delete a line", Keys: "dd"},
		{Mode: core.ModeNormal, Description: "interrupt", Keys: "<C-c>"},
		jumpForward,
	}
	menu := NewSetup(deck, rand.NewPCG(1, 2), core.ActivityDeckRun, core.FirstSideDescription, core.LayoutFlat, nil, nil)

	classic := running(menu, silence)
	if row := answerRow(t, classic.screen); !strings.Contains(row, "2 cards will "+flipNote) {
		t.Errorf("a terminal without the protocol flips <C-c> and <C-i>: the Answer row should say 2 cards will flip, got %q", row)
	}
	hides(t, running(menu, kittyAnswer).screen, flipNote)
}

func TestTheMenuSaysHowManyCardsWillFlipWhenAnswerIsTypeAndTheTerminalLacksTheProtocol(t *testing.T) {
	for _, activity := range drillingActivities {
		classic := running(fallbackMenu(activity, core.AnswerType), tea.WindowSizeMsg{Width: 120, Height: 40}, silence)

		if row := answerRow(t, classic.screen); !strings.Contains(row, "2 cards will "+flipNote) {
			t.Errorf("%s: the Answer row should say 2 cards will flip, got %q", activity, row)
		}
		if notes := strings.Count(classic.screen.View(), flipNote); notes != 1 {
			t.Errorf("%s: the menu says %d times how many cards will flip, want one line", activity, notes)
		}
	}
}

func TestTheMenuSaysNothingOfFlippingWhereNoCardFallsBack(t *testing.T) {
	silent := map[string]app{
		"a terminal with the protocol": running(fallbackMenu(core.ActivityDeckRun, core.AnswerType), kittyAnswer),
		"a terminal yet to answer":     running(fallbackMenu(core.ActivityDeckRun, core.AnswerType), tea.WindowSizeMsg{Width: 120, Height: 40}),
		"Answer flip":                  running(fallbackMenu(core.ActivityDeckRun, core.AnswerFlip), silence),
		"the Reference":                running(fallbackMenu(core.ActivityReference, core.AnswerType), silence),
		"a Deck with no such card":     running(sampleMenu(core.ActivityDeckRun), silence),
	}
	for name, menu := range silent {
		if strings.Contains(menu.screen.View(), flipNote) {
			t.Errorf("%s: the menu should not say how many cards will flip:\n%s", name, menu.screen.View())
		}
	}
}

func TestTheMenusFlipCountFollowsTheAnswerRowAndTheTerminal(t *testing.T) {
	menu := running(fallbackMenu(core.ActivityDeckRun, core.AnswerType), silence, key("k"), key("k"))
	shows(t, menu.screen, flipNote)

	flipping := after(menu, key("l"))
	hides(t, flipping.screen, flipNote)

	typing := after(flipping, key("l"))
	shows(t, typing.screen, flipNote)

	hides(t, after(typing, kittyAnswer).screen, flipNote)
}

func TestTheMenusFlipCountCoversTheCardsTheSelectedActivityWouldDrill(t *testing.T) {
	withoutEditing := []tea.Msg{silence, key(" ")}

	for _, activity := range []core.Activity{core.ActivityDeckRun, core.ActivityEndless} {
		scoped := running(fallbackMenu(activity, core.AnswerType), withoutEditing...)
		if row := answerRow(t, scoped.screen); !strings.Contains(row, "1 card will "+flipNote) {
			t.Errorf("%s scoped to one category: the Answer row should say 1 card will flip, got %q", activity, row)
		}
	}

	wholeDeck := running(fallbackMenu(core.ActivityDailyReview, core.AnswerType), withoutEditing...)
	if row := answerRow(t, wholeDeck.screen); !strings.Contains(row, "2 cards will "+flipNote) {
		t.Errorf("the Daily Review covers the whole Deck: the Answer row should say 2 cards will flip, got %q", row)
	}

	nothing := running(fallbackMenu(core.ActivityDeckRun, core.AnswerType), silence, key("a"))
	shows(t, nothing.screen, "0 of 2 selected")
	hides(t, nothing.screen, flipNote)
}

func TestATerminalThatSaysItHasNoKeyboardEnhancementsOnLacksTheProtocol(t *testing.T) {
	refused := running(fallbackMenu(core.ActivityDeckRun, core.AnswerType), tea.KeyboardEnhancementsMsg{Flags: 0})

	shows(t, refused.screen, "2 cards will "+flipNote)
}

func TestTheProgramGivesTheTerminalAMomentToAnswerBeforeTakingItToLackTheProtocol(t *testing.T) {
	menu := newApp(fallbackMenu(core.ActivityDeckRun, core.AnswerType))
	hides(t, menu.screen, flipNote)

	wait := menu.Init()
	if wait == nil {
		t.Fatal("the program should wait for the terminal's answer")
	}
	silent := after(menu, wait())
	shows(t, silent.screen, "2 cards will "+flipNote)

	answeredLate := after(silent, kittyAnswer)
	hides(t, answeredLate.screen, flipNote)
}

func TestTheMenuStillSaysHowManyCardsWillFlipOnTheWayBackFromADrill(t *testing.T) {
	back := running(fallbackMenu(core.ActivityDeckRun, core.AnswerType), silence, key("enter"), key("esc"), key("esc"))

	if _, ok := back.screen.(SetupModel); !ok {
		t.Fatalf("setup: esc from the drill gave %T, want the menu", back.screen)
	}
	shows(t, back.screen, "2 cards will "+flipNote)
}

// typedIn reports how the program in a terminal, a Deck Run over a card with
// keys alone on show, takes press: the screen it leaves, and whether the
// card was answered by typing at all.
func typedIn(terminalAnswer tea.Msg, keys string, press tea.KeyPressMsg) (answer Screen, typed bool) {
	card := core.Card{Mode: core.ModeNormal, Description: "What the keys do", Keys: keys}
	run := core.NewDeckRun(core.Deck{card}, rand.NewPCG(1, 2), core.FirstSideDescription, core.AnswerType)
	program := running(New(run), terminalAnswer)
	typed = run.AnsweredByTyping()
	return after(program, press).screen, typed
}

func TestTheKeysAClassicTerminalReportsAnswerTheirCards(t *testing.T) {
	const ctrl = tea.ModCtrl
	asAClassicTerminalReportsThem := []struct {
		card  string
		press tea.KeyPressMsg
	}{
		{"<Esc>", tea.KeyPressMsg{Code: tea.KeyEscape}},
		{"<C-[>", tea.KeyPressMsg{Code: tea.KeyEscape}},
		{"<CR>", tea.KeyPressMsg{Code: tea.KeyEnter}},
		{"<C-m>", tea.KeyPressMsg{Code: tea.KeyEnter}},
		{"<Tab>", tea.KeyPressMsg{Code: tea.KeyTab}},
		{"<S-Tab>", tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}},
		{"<BS>", tea.KeyPressMsg{Code: tea.KeyBackspace}},
		{"<C-h>", tea.KeyPressMsg{Code: 'h', Mod: ctrl}},
		{"<C-j>", tea.KeyPressMsg{Code: 'j', Mod: ctrl}},
		{"<C-w>", tea.KeyPressMsg{Code: 'w', Mod: ctrl}},
		{"<C-Space>", tea.KeyPressMsg{Code: tea.KeySpace, Mod: ctrl}},
		{`<C-\>`, tea.KeyPressMsg{Code: '\\', Mod: ctrl}},
		{"<C-]>", tea.KeyPressMsg{Code: ']', Mod: ctrl}},
		{"<C-^>", tea.KeyPressMsg{Code: '^', Mod: ctrl}},
		{"<C-_>", tea.KeyPressMsg{Code: '_', Mod: ctrl}},
		{"<Up>", tea.KeyPressMsg{Code: tea.KeyUp}},
		{"G", tea.KeyPressMsg{Code: 'g', Mod: tea.ModShift, ShiftedCode: 'G', Text: "G"}},
		{"<leader>", tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}},
	}
	for _, tc := range asAClassicTerminalReportsThem {
		answer, typed := typedIn(silence, tc.card, tc.press)
		if !typed {
			t.Errorf("%s is flipped in a classic terminal, want it typed", tc.card)
			continue
		}
		if !strings.Contains(answer.View(), "got it") {
			t.Errorf("%s as a classic terminal reports it does not answer its card:\n%s", tc.card, answer.View())
		}
	}
}

func TestTheKeysOnlyTheKittyProtocolReportsAnswerTheirCardsInATerminalThatHasIt(t *testing.T) {
	const ctrl, shift, alt = tea.ModCtrl, tea.ModShift, tea.ModAlt
	underTheProtocol := []struct {
		card  string
		press tea.KeyPressMsg
	}{
		{"<C-i>", tea.KeyPressMsg{Code: 'i', Mod: ctrl}},
		{"<C-/>", tea.KeyPressMsg{Code: '/', Mod: ctrl}},
		{"<A-j>", tea.KeyPressMsg{Code: 'j', Mod: alt}},
		{"<A-c>", tea.KeyPressMsg{Code: 'c', Mod: alt}},
		{"<S-CR>", tea.KeyPressMsg{Code: tea.KeyEnter, Mod: shift}},
		{"<C-Space>", tea.KeyPressMsg{Code: tea.KeySpace, Mod: ctrl}},
		{"<C-^>", tea.KeyPressMsg{Code: '6', Mod: ctrl | shift, ShiftedCode: '^'}},
		{"<C-^>", tea.KeyPressMsg{Code: '6', Mod: ctrl | shift}},
		{`<C-\>`, tea.KeyPressMsg{Code: '\\', Mod: ctrl}},
		{"<C-]>", tea.KeyPressMsg{Code: ']', Mod: ctrl}},
		{"<Esc>", tea.KeyPressMsg{Code: '[', Mod: ctrl}},
		{"<CR>", tea.KeyPressMsg{Code: 'm', Mod: ctrl}},
	}
	for _, tc := range underTheProtocol {
		answer, typed := typedIn(kittyAnswer, tc.card, tc.press)
		if !typed {
			t.Errorf("%s is flipped in a terminal with the kitty keyboard protocol, want it typed", tc.card)
			continue
		}
		if !strings.Contains(answer.View(), "got it") {
			t.Errorf("%s as the kitty keyboard protocol reports it does not answer its card:\n%s", tc.card, answer.View())
		}
	}
}

func TestCardsWhoseKeysAClassicTerminalMisreportsAreFlippedThere(t *testing.T) {
	misreported := []struct {
		card       string
		arrivingAs tea.KeyPressMsg
	}{
		{"<C-i>", tea.KeyPressMsg{Code: tea.KeyTab}},
		{"<C-/>", tea.KeyPressMsg{Code: '_', Mod: tea.ModCtrl}},
		{"<S-CR>", tea.KeyPressMsg{Code: tea.KeyEnter}},
		{"<C-CR>", tea.KeyPressMsg{Code: tea.KeyEnter}},
		{"<C-@>", tea.KeyPressMsg{Code: tea.KeySpace, Mod: tea.ModCtrl}},
		{"<C-6>", tea.KeyPressMsg{Code: '^', Mod: tea.ModCtrl}},
		{"<A-j>", tea.KeyPressMsg{Code: '∆', Text: "∆"}},
	}
	for _, tc := range misreported {
		pressed, typed := typedIn(silence, tc.card, tc.arrivingAs)
		if typed || strings.Contains(pressed.View(), "you typed") {
			t.Errorf("%s is typed in a classic terminal, where it arrives as another key, want it flipped:\n%s", tc.card, pressed.View())
		}
	}
}
