package tui

import (
	"math/rand/v2"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/chfourie/vimcards/internal/core"
	"github.com/chfourie/vimcards/internal/deck"
)

func sampleMenu(activity core.Activity) SetupModel {
	d := core.Deck{
		{Mode: core.ModeNormal, Description: "next word", Keys: "w", Categories: []string{"motions"}},
		{Mode: core.ModeNormal, Description: "delete a line", Keys: "dd", Categories: []string{"editing"}},
	}
	return NewSetup(d, rand.NewPCG(1, 2), activity, core.FirstSideDescription, core.LayoutFlat, nil, nil)
}

// dailyReviewCard is a Daily Review showing the first card of a pulled
// Ration.
func dailyReviewCard(parent Screen) DailyReviewModel {
	review := core.NewDailyReview(practiceDeck(), core.Progress{}, core.NewDate(2026, 3, 1), 3, core.AnswerType, rand.NewPCG(1, 2))
	m := NewDailyReview(review, func(core.Progress) error { return nil })
	m.parent = parent
	return send(m, pullNextRationKey).(DailyReviewModel)
}

// answered is drill on the answer screen of its first card, after a wrong
// key: no card of the sample decks has z in its keys.
func answered(drill Screen) Screen { return send(drill, "z") }

// typedThrough is deckRun with every card answered by typing its keys and
// moved on from, leaving the run finished. The sample decks' keys are plain
// characters.
func typedThrough(t *testing.T, deckRun Screen) Screen {
	t.Helper()
	run := deckRun.(Model).run
	for cards := 0; !run.Done(); cards++ {
		if cards > 100 {
			t.Fatal("typing every card's keys never finished the Deck Run")
		}
		card, _ := run.Current()
		deckRun = send(deckRun, strings.Split(card.Keys, "")...)
		deckRun = send(deckRun, " ")
	}
	return deckRun
}

// outcome is where one key press left the TUI.
type outcome struct {
	screen Screen
	cmd    tea.Cmd
}

func press(screen Screen, k string) outcome { return pressed(screen, key(k)) }

func pressed(screen Screen, msg tea.KeyPressMsg) outcome {
	next, cmd := screen.Update(msg)
	return outcome{next, cmd}
}

// chord is a key press as a terminal with the kitty keyboard protocol
// reports it.
type chord struct {
	name  string
	press tea.KeyPressMsg
}

// The chords a classic terminal reports as esc, enter, space and tab, which
// the controls keep taking as those keys.
var (
	escChords = []chord{
		{"esc", key("esc")},
		{"ctrl+[", key("ctrl+[")},
		{"shift+esc", tea.KeyPressMsg{Code: tea.KeyEscape, Mod: tea.ModShift}},
	}
	enterChords = []chord{
		{"enter", key("enter")},
		{"ctrl+m", key("ctrl+m")},
		{"shift+enter", tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift}},
		{"ctrl+enter", tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModCtrl}},
		{"ctrl+shift+m", tea.KeyPressMsg{Code: 'm', Mod: tea.ModCtrl | tea.ModShift}},
		{"keypad enter", tea.KeyPressMsg{Code: tea.KeyKpEnter}},
	}
	spaceChords = []chord{
		{"space", key(" ")},
		{"shift+space", tea.KeyPressMsg{Code: tea.KeySpace, Mod: tea.ModShift, Text: " "}},
	}
	tabChords = []chord{
		{"tab", key("tab")},
		{"ctrl+i", ctrlI},
		{"ctrl+shift+i", tea.KeyPressMsg{Code: 'i', Mod: tea.ModCtrl | tea.ModShift}},
	}
)

func (o outcome) quits() bool { return o.cmd != nil && o.cmd() == tea.Quit() }

func (o outcome) showsMenu() bool {
	_, ok := o.screen.(SetupModel)
	return ok
}

func (o outcome) showsHelp() bool {
	switch m := o.screen.(type) {
	case SetupModel:
		return m.showHelp
	case Model:
		return m.showHelp
	case EndlessModel:
		return m.showHelp
	case DailyReviewModel:
		return m.showHelp
	case ReferenceModel:
		return m.showHelp
	case PacksModel:
		return m.showHelp
	case pauseScreen:
		return m.showHelp
	}
	return false
}

func TestCtrlOpenBracketIsEscOnEveryScreen(t *testing.T) {
	menu := menuOf
	todaysKeys := func(parent Screen) Screen {
		m, _ := todaysKeysScreen(t, parent)
		return m
	}
	packs := func() Screen {
		m, _ := samplePacks(t)
		return m
	}
	directRun := answered(New(core.NewDeckRun(practiceDeck(), rand.NewPCG(1, 2), core.FirstSideDescription, core.AnswerType)))
	keysFirstRun := New(core.NewDeckRun(practiceDeck(), rand.NewPCG(1, 2), core.FirstSideKeys, core.AnswerType))
	directEndless := answered(NewEndless(core.NewEndlessRun(practiceDeck(), rand.NewPCG(1, 2), core.FirstSideDescription, core.AnswerType)))
	keysFirstEndless := NewEndless(core.NewEndlessRun(practiceDeck(), rand.NewPCG(1, 2), core.FirstSideKeys, core.AnswerType))

	cases := []struct {
		name   string
		screen Screen
		does   string
		want   func(outcome) bool
	}{
		{"the menu", menu(core.ActivityDeckRun), "quits", outcome.quits},
		{"the menu's help", send(menu(core.ActivityDeckRun), "?"), "closes help", helpCloses},
		{"a Deck Run's answer screen from the menu", answered(send(menu(core.ActivityDeckRun), "enter")), "returns to the menu", outcome.showsMenu},
		{"a Deck Run's answer screen launched directly", directRun, "quits", outcome.quits},
		{"a keys-first Deck Run launched directly", keysFirstRun, "quits", outcome.quits},
		{"a Deck Run's help", send(directRun, "?"), "closes help", helpCloses},
		{"Endless Mode's answer screen from the menu", answered(send(menu(core.ActivityEndless), "enter")), "returns to the menu", outcome.showsMenu},
		{"Endless Mode's answer screen launched directly", directEndless, "quits", outcome.quits},
		{"keys-first Endless Mode launched directly", keysFirstEndless, "quits", outcome.quits},
		{"Endless Mode's help", send(directEndless, "?"), "closes help", helpCloses},
		{"a Daily Review's answer screen from the menu", answered(dailyReviewCard(menu(core.ActivityDailyReview))), "returns to the menu", outcome.showsMenu},
		{"a Daily Review's answer screen launched directly", answered(dailyReviewCard(nil)), "quits", outcome.quits},
		{"a Daily Review's help", send(answered(dailyReviewCard(nil)), "?"), "closes help", helpCloses},
		{"Today's keys from the menu", todaysKeys(menu(core.ActivityDailyReview)), "returns to the menu", outcome.showsMenu},
		{"Today's keys launched directly", todaysKeys(nil), "quits", outcome.quits},
		{"Today's keys' help", send(todaysKeys(nil), "?"), "closes help", helpCloses},
		{"a practice round's answer screen", answered(send(todaysKeys(nil), practiseTodaysKeysKey)), "returns to Today's keys", func(o outcome) bool {
			m, ok := o.screen.(DailyReviewModel)
			return ok && m.review.Done()
		}},
		{"the Reference from the menu", sampleRef(menu(core.ActivityReference)), "returns to the menu", outcome.showsMenu},
		{"the Reference launched directly", sampleRef(nil), "quits", outcome.quits},
		{"the Reference's help", send(sampleRef(nil), "?"), "closes help", helpCloses},
		{"a Reference search", send(sampleRef(nil), "/", "d"), "cancels the search", func(o outcome) bool {
			m, ok := o.screen.(ReferenceModel)
			return ok && !m.searching && m.query == "" && !o.quits()
		}},
		{"the Packs screen", packs(), "returns to the menu", outcome.showsMenu},
		{"the Packs screen's help", send(packs(), "?"), "closes help", helpCloses},
		{"a Pack reset confirmation", send(packs(), "R"), "dismisses the confirmation", func(o outcome) bool {
			m, ok := o.screen.(PacksModel)
			return ok && !m.confirmingReset
		}},
	}
	for _, tc := range cases {
		for _, k := range escChords {
			if !tc.want(pressed(tc.screen, k.press)) {
				t.Errorf("%s on %s: want it %s", k.name, tc.name, tc.does)
			}
		}
	}
}

// controlCase is a screen, built afresh for every key press, and what one of
// its control keys should do there.
type controlCase struct {
	name   string
	screen func() Screen
	does   string
	want   func(outcome) bool
}

func checkControl(t *testing.T, cases []controlCase, chords []chord) {
	t.Helper()
	for _, tc := range cases {
		for _, k := range chords {
			if !tc.want(pressed(tc.screen(), k.press)) {
				t.Errorf("%s on %s: want it %s", k.name, tc.name, tc.does)
			}
		}
	}
}

func menuOf(activity core.Activity) Screen { return sampleMenu(activity) }

func helpCloses(o outcome) bool { return !o.showsHelp() }

// spaceOrEnterCases are the screens where space and enter do the same.
func spaceOrEnterCases(t *testing.T) []controlCase {
	deckRun := func() Screen { return send(menuOf(core.ActivityDeckRun), "enter") }
	keysFirstRun := func() Screen {
		return New(core.NewDeckRun(practiceDeck(), rand.NewPCG(1, 2), core.FirstSideKeys, core.AnswerType))
	}
	endless := func() Screen { return send(menuOf(core.ActivityEndless), "enter") }
	keysFirstEndless := func() Screen {
		return NewEndless(core.NewEndlessRun(practiceDeck(), rand.NewPCG(1, 2), core.FirstSideKeys, core.AnswerType))
	}

	return []controlCase{
		{"the menu's help", func() Screen { return send(menuOf(core.ActivityDeckRun), "?") }, "closes help", helpCloses},
		{"a keys-first Deck Run", keysFirstRun, "flips the card", func(o outcome) bool {
			return o.screen.(Model).run.Flipped()
		}},
		{"a Deck Run's answer screen", func() Screen { return answered(deckRun()) }, "moves on to the next card", func(o outcome) bool {
			run := o.screen.(Model).run
			return run.Requeued() == 1 && onTypingScreen(run)
		}},
		{"a finished Deck Run", func() Screen { return typedThrough(t, deckRun()) }, "returns to the menu", outcome.showsMenu},
		{"a Deck Run's help", func() Screen { return send(answered(deckRun()), "?") }, "closes help", func(o outcome) bool {
			return !o.showsHelp() && onAnswerScreen(o.screen.(Model).run)
		}},
		{"keys-first Endless Mode", keysFirstEndless, "flips the card", func(o outcome) bool {
			return o.screen.(EndlessModel).run.Flipped()
		}},
		{"a flipped Endless Mode card", func() Screen { return send(keysFirstEndless(), " ") }, "deals the next card", func(o outcome) bool {
			return !o.screen.(EndlessModel).run.Flipped()
		}},
		{"Endless Mode's answer screen", func() Screen { return answered(endless()) }, "deals the next card", func(o outcome) bool {
			return onTypingScreen(o.screen.(EndlessModel).run)
		}},
		{"Endless Mode's help", func() Screen { return send(answered(endless()), "?") }, "closes help", func(o outcome) bool {
			return !o.showsHelp() && onAnswerScreen(o.screen.(EndlessModel).run)
		}},
		{"a Daily Review's answer screen", func() Screen { return answered(dailyReviewCard(nil)) }, "moves on to the next card", func(o outcome) bool {
			review := o.screen.(DailyReviewModel).review
			return review.Requeued() == 1 && onTypingScreen(review)
		}},
		{"a Daily Review's help", func() Screen { return send(answered(dailyReviewCard(nil)), "?") }, "closes help", func(o outcome) bool {
			return !o.showsHelp() && onAnswerScreen(o.screen.(DailyReviewModel).review)
		}},
		{"a paused Typed answer's help", func() Screen { return send(deckRun(), "ctrl+c", "?") }, "closes help", func(o outcome) bool {
			_, paused := o.screen.(pauseScreen)
			return paused && !o.showsHelp()
		}},
		{"the Reference's help", func() Screen { return send(sampleRef(nil), "?") }, "closes help", helpCloses},
		{"the Packs screen's help", func() Screen {
			m, _ := samplePacks(t)
			return send(m, "?")
		}, "closes help", helpCloses},
	}
}

func TestCtrlMIsEnterOnEveryScreen(t *testing.T) {
	enterOnly := []controlCase{
		{"the menu", func() Screen { return menuOf(core.ActivityDeckRun) }, "starts the Deck Run", func(o outcome) bool {
			_, ok := o.screen.(Model)
			return ok
		}},
		{"a paused Typed answer", func() Screen { return send(menuOf(core.ActivityDeckRun), "enter", "ctrl+c") }, "resumes the card", func(o outcome) bool {
			m, ok := o.screen.(Model)
			return ok && onTypingScreen(m.run)
		}},
		{"Today's keys from the menu", func() Screen {
			m, _ := todaysKeysScreen(t, menuOf(core.ActivityDailyReview))
			return m
		}, "returns to the menu", outcome.showsMenu},
		{"a Reference search", func() Screen { return send(sampleRef(nil), "/", "d") }, "accepts the search", func(o outcome) bool {
			m := o.screen.(ReferenceModel)
			return !m.searching && m.query == "d"
		}},
	}

	checkControl(t, append(spaceOrEnterCases(t), enterOnly...), enterChords)
}

func TestShiftSpaceIsSpaceOnEveryScreen(t *testing.T) {
	spaceOnly := []controlCase{
		{"the menu's Activity row", func() Screen { return menuOf(core.ActivityDeckRun) }, "choose the next Activity", func(o outcome) bool {
			return o.screen.(SetupModel).activity == core.ActivityEndless
		}},
		{"a category of the menu", func() Screen { return send(menuOf(core.ActivityDeckRun), "G") }, "take the category out of Scope", func(o outcome) bool {
			return len(o.screen.(SetupModel).scope()) == 1
		}},
		{"the Packs screen", func() Screen {
			m, _ := samplePacks(t)
			return m
		}, "disable the selected Pack", func(o outcome) bool {
			m := o.screen.(PacksModel)
			return m.selected().State == deck.PackDisabled
		}},
	}

	checkControl(t, append(spaceOrEnterCases(t), spaceOnly...), spaceChords)
}

func TestCtrlIIsTabInTheReference(t *testing.T) {
	checkControl(t, []controlCase{
		{"the flat Reference", func() Screen { return sampleRef(nil) }, "switch to the two-pane layout", func(o outcome) bool {
			return o.screen.(ReferenceModel).layout == core.LayoutTwoPane
		}},
		{"the two-pane Reference", func() Screen { return send(sampleRef(nil), "tab") }, "switch to the flat layout", func(o outcome) bool {
			return o.screen.(ReferenceModel).layout == core.LayoutFlat
		}},
	}, tabChords)
}

func TestCtrlShiftWithALetterIsCtrlWithThatLetter(t *testing.T) {
	ctrlShift := func(letter rune) tea.KeyPressMsg {
		return tea.KeyPressMsg{Code: letter, Mod: tea.ModCtrl | tea.ModShift}
	}

	down := pressed(sampleRef(nil), ctrlShift('d')).screen.(ReferenceModel)
	if want := send(sampleRef(nil), "ctrl+d").(ReferenceModel).offset; want == 0 || down.offset != want {
		t.Errorf("ctrl+shift+d scrolled the Reference to line %d, want %d as ctrl+d does", down.offset, want)
	}
	if up := pressed(down, ctrlShift('u')).screen.(ReferenceModel); up.offset != 0 {
		t.Errorf("ctrl+shift+u left the Reference at line %d, want the top as ctrl+u does", up.offset)
	}
	if !pressed(menuOf(core.ActivityDeckRun), ctrlShift('c')).quits() {
		t.Error("ctrl+shift+c on the menu: want it to quit as ctrl+c does")
	}
}

func TestTheTypingScreenStillTellsApartTheKeysTheControlsTakeAsOne(t *testing.T) {
	keptApart := []struct {
		card  string
		press tea.KeyPressMsg
		typed string
	}{
		{"<Tab>", ctrlI, "<C-i>"},
		{"<CR>", tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift}, "<S-CR>"},
		{"<CR>", tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModCtrl}, "<C-CR>"},
		{"<leader>", tea.KeyPressMsg{Code: tea.KeySpace, Mod: tea.ModShift, Text: " "}, "<S-Space>"},
		{"dd", tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl | tea.ModShift}, "<C-S-c>"},
	}
	for _, tc := range keptApart {
		answer, _ := typedIn(kittyAnswer, tc.card, tc.press)
		shows(t, answer, "missed it", "you typed", tc.typed)
	}
}

func TestCtrlCQuitsFromEveryScreen(t *testing.T) {
	menu := sampleMenu(core.ActivityDeckRun)
	todaysKeys, _ := todaysKeysScreen(t, menu)
	packs, _ := samplePacks(t)

	screens := map[string]Screen{
		"the menu":                   menu,
		"a paused Typed answer":      send(menu, "enter", "ctrl+c"),
		"a Deck Run's answer screen": answered(send(menu, "enter")),
		"a keys-first Deck Run":      New(core.NewDeckRun(practiceDeck(), rand.NewPCG(1, 2), core.FirstSideKeys, core.AnswerType)),
		"paused Endless Mode":        send(sampleMenu(core.ActivityEndless), "enter", "ctrl+c"),
		"Endless Mode, answered":     answered(send(sampleMenu(core.ActivityEndless), "enter")),
		"keys-first Endless Mode":    NewEndless(core.NewEndlessRun(practiceDeck(), rand.NewPCG(1, 2), core.FirstSideKeys, core.AnswerType)),
		"a paused Daily Review":      send(dailyReviewCard(menu), "ctrl+c"),
		"a Daily Review, answered":   answered(dailyReviewCard(menu)),
		"Today's keys":               todaysKeys,
		"a paused practice round":    send(todaysKeys, practiseTodaysKeysKey, "ctrl+c"),
		"a practice round, answered": answered(send(todaysKeys, practiseTodaysKeysKey)),
		"the Reference":              sampleRef(menu),
		"the Packs screen":           packs,
		"a Reference search":         send(sampleRef(menu), "/", "d"),
		"a Pack reset confirmation":  send(packs, "R"),
	}
	for name, screen := range screens {
		if !press(screen, "ctrl+c").quits() {
			t.Errorf("ctrl+c on %s: want it to quit", name)
		}
		if !press(send(screen, "?"), "ctrl+c").quits() {
			t.Errorf("ctrl+c on %s after ?: want it to quit", name)
		}
	}
}
