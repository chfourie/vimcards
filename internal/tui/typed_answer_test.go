package tui

import (
	"math/rand/v2"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/chfourie/vimcards/internal/core"
)

var findFiles = core.Card{
	Mode:        core.ModeNormal,
	Description: "Find files",
	Keys:        "<leader>ff",
	Alternates:  []string{"<leader><Space>"},
}

// typedDeckRun is the Deck Run screen over cards, description side first, in
// a terminal that reports every key.
func typedDeckRun(cards ...core.Card) Model {
	run := core.NewDeckRun(core.Deck(cards), rand.NewPCG(1, 2), core.FirstSideDescription, core.AnswerType)
	run.InTerminal(core.TerminalKitty)
	return New(run)
}

func shows(t *testing.T, screen Screen, wanted ...string) {
	t.Helper()
	for _, text := range wanted {
		if !strings.Contains(screen.View(), text) {
			t.Errorf("screen should show %q:\n%s", text, screen.View())
		}
	}
}

func hides(t *testing.T, screen Screen, unwanted ...string) {
	t.Helper()
	for _, text := range unwanted {
		if strings.Contains(screen.View(), text) {
			t.Errorf("screen should not show %q:\n%s", text, screen.View())
		}
	}
}

func TestTheTypingScreenShowsTheDescriptionAndEchoesTheKeysTyped(t *testing.T) {
	typing := typedDeckRun(findFiles)

	shows(t, typing, "Find files")
	hides(t, typing, "<leader>ff", "flip", "<Space>")

	typing = send(typing, " ").(Model)
	shows(t, typing, "Find files", "<Space>")

	typing = send(typing, "f").(Model)
	shows(t, typing, "Find files", "<Space>f")
	hides(t, typing, "<leader>ff", "got it", "missed it")
}

func TestOnTheTypingScreenTheControlKeysAreAnswerInput(t *testing.T) {
	for _, k := range []string{"q", "?", "esc", "ctrl+[", " ", "enter", "ctrl+m", "y", "n"} {
		o := press(typedDeckRun(findFiles), k)

		m, ok := o.screen.(Model)
		if o.quits() || o.showsHelp() || !ok {
			t.Errorf("%s on the typing screen acted as a control, want it taken as a key of the answer", k)
			continue
		}
		if k == " " {
			if !onTypingScreen(m.run) || len(m.run.TypedAnswer().Typed) != 1 {
				t.Errorf("space is the first key of <leader>ff: want the answer still pending with one key typed")
			}
		} else if got := m.run.TypedAnswer().Outcome; got != core.OutcomeMissedIt {
			t.Errorf("%s is no key of <leader>ff: the answer is %v, want missed it", k, got)
		}
	}
}

func TestAKeyCardNotationCannotWriteIsNotCountedAsAWrongKey(t *testing.T) {
	typing := typedDeckRun(findFiles)

	next, _ := typing.Update(tea.KeyPressMsg{Code: tea.KeyCapsLock})

	if answer := next.(Model).run.TypedAnswer(); answer.Outcome != core.OutcomePending || len(answer.Typed) != 0 {
		t.Errorf("caps lock changed the answer to %+v, want it ignored", answer)
	}
}

func TestTheAnswerScreenFollowsATypedAnswerRightOrWrong(t *testing.T) {
	gotIt := send(typedDeckRun(findFiles), " ", "f", "f")
	shows(t, gotIt, "got it", "<Space>ff", "<leader>ff", "<leader><Space>", "space/enter")
	hides(t, gotIt, "missed it", "Find files")

	missedIt := send(typedDeckRun(findFiles), " ", "f", "g")
	shows(t, missedIt, "missed it", "<Space>fg", "<leader>ff", "<leader><Space>", "space/enter")
	hides(t, missedIt, "got it", "Find files")
}

func TestSpaceOrEnterMovesOnFromTheAnswerScreen(t *testing.T) {
	for _, k := range []string{" ", "enter", "ctrl+m"} {
		gotIt := send(typedDeckRun(findFiles), " ", "f", "f", k)
		shows(t, gotIt, "Run complete")

		missedIt := send(typedDeckRun(findFiles), "x", k).(Model)
		shows(t, missedIt, "Find files", "1 re-queued")
		if !onTypingScreen(missedIt.run) {
			t.Errorf("%s after a miss should deal the re-queued card for another Typed answer", k)
		}
	}
}

func TestTheAnswerScreenKeepsTheDrillControls(t *testing.T) {
	menu := sampleMenu(core.ActivityDeckRun)
	answerScreen := func() Screen { return answered(send(menu, "enter")) }

	for _, k := range []string{"esc", "ctrl+["} {
		if !press(answerScreen(), k).showsMenu() {
			t.Errorf("%s on the answer screen should return to the menu", k)
		}
	}
	if !press(answerScreen(), "q").quits() {
		t.Error("q on the answer screen should quit")
	}
	if !press(answerScreen(), "?").showsHelp() {
		t.Error("? on the answer screen should open help")
	}
	for _, k := range []string{"y", "n", "z"} {
		m := press(answerScreen(), k).screen.(Model)
		if !onAnswerScreen(m.run) || m.run.Requeued() != 0 {
			t.Errorf("%s on the answer screen should do nothing", k)
		}
	}
}

func TestCtrlOpenBracketAnswersAnEscCardAndIsBackOnTheAnswerScreen(t *testing.T) {
	leaveInsertMode := core.Card{Mode: core.ModeInsert, Description: "Leave insert mode", Keys: "<Esc>"}
	menu := sampleMenu(core.ActivityDeckRun)

	for _, k := range []string{"esc", "ctrl+["} {
		drill := typedDeckRun(leaveInsertMode)
		drill.parent = menu

		gotIt := press(drill, k)
		if got := gotIt.screen.(Model).run.TypedAnswer().Outcome; got != core.OutcomeGotIt || gotIt.showsMenu() {
			t.Fatalf("%s on an <Esc> card is %v, want got it", k, got)
		}
		if !press(gotIt.screen, k).showsMenu() {
			t.Errorf("%s on the answer screen should go back to the menu", k)
		}
	}
}

func TestKeyPressesOfEveryKindAnswerACardAndAreEchoedInCardNotation(t *testing.T) {
	card := core.Card{Mode: core.ModeNormal, Description: "Many kinds of key", Keys: "<C-w>G<Tab><CR><A-j><BS>"}
	presses := []tea.KeyPressMsg{
		{Code: 'w', Mod: tea.ModCtrl},
		{Code: 'g', Mod: tea.ModShift, ShiftedCode: 'G', Text: "G"},
		{Code: tea.KeyTab},
		{Code: 'm', Mod: tea.ModCtrl},
		{Code: 'j', Mod: tea.ModAlt},
		{Code: tea.KeyBackspace},
	}

	var drill Screen = typedDeckRun(card)
	for _, press := range presses[:len(presses)-1] {
		drill, _ = drill.Update(press)
	}
	shows(t, drill, "<C-w>G<Tab><C-m><A-j>")
	drill, _ = drill.Update(presses[len(presses)-1])

	if got := drill.(Model).run.TypedAnswer().Outcome; got != core.OutcomeGotIt {
		t.Errorf("the answer is %v, want got it", got)
	}
}

func TestCardsThatCannotBeTypedStillFlipAndSelfGrade(t *testing.T) {
	unreadable := core.Card{Mode: core.ModeNormal, Description: "Surround a motion", Keys: "<Plug>(surround)"}
	flipping := map[string]Model{
		"a card vimcards cannot read":  typedDeckRun(unreadable),
		"a card shown keys side first": New(core.NewDeckRun(core.Deck{findFiles}, rand.NewPCG(1, 2), core.FirstSideKeys, core.AnswerType)),
		"a run whose Answer is flip":   New(core.NewDeckRun(core.Deck{findFiles}, rand.NewPCG(1, 2), core.FirstSideDescription, core.AnswerFlip)),
	}
	for name, drill := range flipping {
		shows(t, drill, "flip")

		flipped := send(drill, " ").(Model)
		if !flipped.run.Flipped() {
			t.Errorf("%s: space should flip the card", name)
		}
		shows(t, flipped, "got it", "missed it")
		hides(t, flipped, "you typed")

		if graded := send(flipped, "y").(Model); !graded.run.Done() {
			t.Errorf("%s: y should Self-grade the flipped card", name)
		}
	}
}

func TestADeckRunIsDrilledToTheEndByTyping(t *testing.T) {
	var drill Screen = sampleMenu(core.ActivityDeckRun)
	drill = send(drill, "enter")

	drill = send(drill, "z", " ")
	drill = typedThrough(t, drill)

	shows(t, drill, "Run complete", "1 re-queue")
}
