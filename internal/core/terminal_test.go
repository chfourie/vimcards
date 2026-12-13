package core

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// typedRunIn is a description-first Deck Run over cards that takes Typed
// answers in terminal.
func typedRunIn(terminal Terminal, cards ...Card) *DeckRun {
	run := NewDeckRun(Deck(cards), rand.NewPCG(1, 2), FirstSideDescription, AnswerType)
	run.InTerminal(terminal)
	return run
}

func TestACardWhoseKeysNeedTheKittyKeyboardProtocolIsTypedOnlyInATerminalThatHasIt(t *testing.T) {
	needTheProtocol := map[string][]string{
		"<C-i>":      {"<C-i>"},
		"<C-/>":      {"<C-/>"},
		"<S-CR>":     {"<S-CR>"},
		"<C-CR>":     {"<C-CR>"},
		"<A-j>":      {"<A-j>"},
		"<A-J>":      {"<A-J>"},
		"<M-x>":      {"<A-x>"},
		"<A-CR>":     {"<A-CR>"},
		"<C-A-h>":    {"<C-A-h>"},
		"<C-S-x>":    {"<C-S-x>"},
		"<C-@>":      {"<C-@>"},
		"<C-6>":      {"<C-6>"},
		"<C-;>":      {"<C-;>"},
		"<C-Tab>":    {"<C-Tab>"},
		"<C-BS>":     {"<C-BS>"},
		"<S-Space>":  {"<S-Space>"},
		"<C-Left>":   {"<C-Left>"},
		"<S-Up>":     {"<S-Up>"},
		"<C-w><C-i>": {"<C-w>", "<C-i>"},
		"g<A-j>":     {"g", "<A-j>"},
	}
	for keys, typed := range needTheProtocol {
		selfGrades(t, typedRunIn(TerminalClassic, normal(keys)), "a terminal without the kitty keyboard protocol")

		kitty := typedRunIn(TerminalKitty, normal(keys))
		if !kitty.AnsweredByTyping() {
			t.Errorf("%s is flipped in a terminal with the kitty keyboard protocol, want it typed", keys)
			continue
		}
		if got := typeKeys(kitty, typed...); got != OutcomeGotIt {
			t.Errorf("typing %v for %s in a terminal with the kitty keyboard protocol is %v, want got it", typed, keys, got)
		}
	}
}

func TestCardsWhoseKeysAClassicTerminalReportsAreTypedInBothKindsOfTerminal(t *testing.T) {
	reportedEverywhere := map[string][]string{
		"dd":         {"d", "d"},
		"G":          {"G"},
		"<C-w>s":     {"<C-w>", "s"},
		"<C-a>":      {"<C-a>"},
		"<C-h>":      {"<C-h>"},
		"<C-j>":      {"<C-j>"},
		"<C-z>":      {"<C-z>"},
		"<BS>":       {"<BS>"},
		"<Tab>":      {"<Tab>"},
		"<S-Tab>":    {"<S-Tab>"},
		"<CR>":       {"<CR>"},
		"<C-m>":      {"<CR>"},
		"<Esc>":      {"<Esc>"},
		"<C-[>":      {"<Esc>"},
		"<Esc><Esc>": {"<C-[>", "<Esc>"},
		"<C-Space>":  {"<C-Space>"},
		`<C-\><C-n>`: {`<C-\>`, "<C-n>"},
		"<C-]>":      {"<C-]>"},
		"<C-^>":      {"<C-^>"},
		"<C-_>":      {"<C-_>"},
		"<Space>":    {"<Space>"},
		"<leader>ff": {"<Space>", "f", "f"},
		"<Up>":       {"<Up>"},
		"<PageDown>": {"<PageDown>"},
		"<Del>":      {"<Del>"},
		"<F5>":       {"<F5>"},
		"f{char}":    {"f", "x"},
		"{count}G":   {"4", "2", "G"},
		"d{motion}":  {"d"},
		":w":         {":", "w"},
	}
	for keys, typed := range reportedEverywhere {
		for _, terminal := range []Terminal{TerminalClassic, TerminalKitty} {
			run := typedRunIn(terminal, normal(keys))
			if !run.AnsweredByTyping() {
				t.Errorf("%s is flipped in %v, want it typed in both kinds of terminal", keys, terminal)
				continue
			}
			if got := typeKeys(run, typed...); got != OutcomeGotIt {
				t.Errorf("typing %v for %s in %v is %v, want got it", typed, keys, terminal, got)
			}
		}
	}
}

func TestACardWithThePauseKeyOrACommandKeyChordInItsCombinationAlwaysFlips(t *testing.T) {
	for _, keys := range []string{"<C-c>", "<C-w><C-c>", "<C-C>", "<D-s>", "<D-S-p>", "<C-D-f>", "g<D-v>"} {
		for _, terminal := range []Terminal{TerminalClassic, TerminalKitty} {
			selfGrades(t, typedRunIn(terminal, normal(keys)), "a combination with <C-c> or a Command-key chord")
		}
	}
}

func TestAnAlternateThatCannotBeTypedIsNotMatchedAndTheCardStaysTypedByItsCanonicalCombination(t *testing.T) {
	everywhere := []Terminal{TerminalClassic, TerminalKitty}
	unmatched := []struct {
		card      Card
		alternate string
		in        []Terminal
	}{
		{normal("<Esc>", "<C-c>"), "<C-c>", everywhere},
		{normal("u", "<D-z>"), "<D-z>", everywhere},
		{normal("H", "<A-h>"), "<A-h>", []Terminal{TerminalClassic}},
		{normal("<Tab>", "<C-i>"), "<C-i>", []Terminal{TerminalClassic}},
	}
	for _, tc := range unmatched {
		for _, terminal := range tc.in {
			run := typedRunIn(terminal, tc.card)
			if !run.AnsweredByTyping() {
				t.Errorf("%s with the Alternate %s is flipped in %v, want it typed", tc.card.Keys, tc.alternate, terminal)
				continue
			}
			if got := typeKeys(run, tc.alternate); got != OutcomeMissedIt {
				t.Errorf("typing the Alternate %s of %s in %v is %v, want missed it", tc.alternate, tc.card.Keys, terminal, got)
			}
			if got := typeKeys(typedRunIn(terminal, tc.card), tc.card.Keys); got != OutcomeGotIt {
				t.Errorf("typing %s in %v is %v, want got it", tc.card.Keys, terminal, got)
			}
		}
	}

	for _, card := range []Card{normal("H", "<A-h>"), normal("<Tab>", "<C-i>")} {
		if got := typeKeys(typedRunIn(TerminalKitty, card), card.Alternates[0]); got != OutcomeGotIt {
			t.Errorf("typing the Alternate %s of %s in %v is %v, want got it", card.Alternates[0], card.Keys, TerminalKitty, got)
		}
	}
}

func TestACardStillWaitingForItsAnswerIsDecidedAfreshWhenTheTerminalTurnsOutToHaveTheProtocol(t *testing.T) {
	run := NewDeckRun(Deck{normal("<C-i>", "<A-o>")}, rand.NewPCG(1, 2), FirstSideDescription, AnswerType)
	if run.AnsweredByTyping() {
		t.Fatal("until the terminal says it has the kitty keyboard protocol a <C-i> card should be flipped")
	}

	run.InTerminal(TerminalKitty)

	if !run.AnsweredByTyping() || run.Flipped() || run.VisibleSide() != SideDescription {
		t.Fatal("the <C-i> card on show should now be answered by typing, description side up")
	}
	if got := typeKeys(run, "<A-o>"); got != OutcomeGotIt {
		t.Errorf("typing the Alternate <A-o> is %v, want got it", got)
	}
}

func TestACardAlreadyFlippedStaysFlippedWhenTheTerminalTurnsOutToHaveTheProtocol(t *testing.T) {
	run := NewDeckRun(Deck{normal("<C-i>"), normal("<A-j>")}, rand.NewPCG(1, 2), FirstSideDescription, AnswerType)
	first, _ := run.Current()
	run.Flip()

	run.InTerminal(TerminalKitty)

	if run.AnsweredByTyping() || !run.Flipped() {
		t.Fatalf("the flipped %s card should stay flipped", first.Keys)
	}
	run.Grade(true)
	if next, _ := run.Current(); !run.AnsweredByTyping() {
		t.Errorf("the next card, %s, should be answered by typing", next.Keys)
	}
}

func TestATypedAnswerAlreadyBegunCarriesOnWhenTheTerminalTurnsOutToHaveTheProtocol(t *testing.T) {
	run := NewDeckRun(Deck{normal("gUU", "g<A-u>")}, rand.NewPCG(1, 2), FirstSideDescription, AnswerType)
	typeKeys(run, "g")

	run.InTerminal(TerminalKitty)

	if got, want := run.TypedAnswer().Typed, []string{"g"}; !slices.Equal(got, want) {
		t.Fatalf("the keys typed so far are %v, want %v kept", got, want)
	}
	if got := typeKeys(run, "U", "U"); got != OutcomeGotIt {
		t.Errorf("finishing gUU is %v, want got it", got)
	}
}

func TestACardSwitchedToFlippingStaysSoWhenTheTerminalTurnsOutToHaveTheProtocol(t *testing.T) {
	run := NewDeckRun(Deck{normal("dd")}, rand.NewPCG(1, 2), FirstSideDescription, AnswerType)
	run.AnswerByFlipping()

	run.InTerminal(TerminalKitty)

	if run.AnsweredByTyping() {
		t.Fatal("a card switched to flipping for this showing should stay answered by flipping")
	}
	run.Flip()
	run.Grade(true)
	if !run.Done() {
		t.Error("the card should be Self-graded")
	}
}

// protocolCards are cards whose keys only a terminal with the kitty keyboard
// protocol reports.
var protocolCards = map[string]bool{"<C-i>": true, "<A-j>": true, "<C-/>": true}

// mixedDeck holds plain cards and protocolCards.
func mixedDeck() Deck {
	deck := testDeck(5)
	for keys := range protocolCards {
		deck = append(deck, normal(keys))
	}
	return deck
}

// typedWhere says how a card of mixedDeck dealt description side first
// should be answered: typed everywhere, unless its keys need the protocol
// and the terminal lacks it.
func typedWhere(answer Answer, terminal Terminal, card Card) bool {
	return answer == AnswerType && (terminal == TerminalKitty || !protocolCards[card.Keys])
}

var answersAndTerminals = []struct {
	answer   Answer
	terminal Terminal
}{
	{AnswerType, TerminalClassic},
	{AnswerType, TerminalKitty},
	{AnswerFlip, TerminalClassic},
	{AnswerFlip, TerminalKitty},
}

func TestTheTerminalDecidesWhichCardsOfADeckRunAreTyped(t *testing.T) {
	for _, tt := range answersAndTerminals {
		run := NewDeckRun(mixedDeck(), rand.NewPCG(3, 4), FirstSideRandom, tt.answer)
		run.InTerminal(tt.terminal)
		typed := 0

		for !run.Done() {
			card, _ := run.Current()
			want := run.CurrentSide() == SideDescription && typedWhere(tt.answer, tt.terminal, card)
			if got := run.AnsweredByTyping(); got != want {
				t.Fatalf("Answer %s in %v: %q dealt %s side first is answered by typing: %v, want %v",
					tt.answer, tt.terminal, card.Keys, run.CurrentSide(), got, want)
			}
			if run.AnsweredByTyping() {
				typed++
				typeInto(run, "z")
				run.Next()
			}
			run.Flip()
			run.Grade(true)
		}
		if tt.answer == AnswerType && typed == 0 {
			t.Errorf("setup: Answer %s in %v typed no card", tt.answer, tt.terminal)
		}
	}
}

func TestTheTerminalDecidesWhichCardsOfEndlessModeAreTyped(t *testing.T) {
	for _, tt := range answersAndTerminals {
		run := NewEndlessRun(mixedDeck(), rand.NewPCG(1, 1), FirstSideDescription, tt.answer)
		run.InTerminal(tt.terminal)
		flipped := 0

		for range 200 {
			card := run.Current()
			if got, want := run.AnsweredByTyping(), typedWhere(tt.answer, tt.terminal, card); got != want {
				t.Fatalf("Answer %s in %v: %q is answered by typing: %v, want %v", tt.answer, tt.terminal, card.Keys, got, want)
			}
			if !run.AnsweredByTyping() {
				flipped++
			}
			run.Advance()
		}
		if tt.terminal == TerminalClassic && flipped == 0 {
			t.Errorf("setup: Answer %s in %v flipped no card", tt.answer, tt.terminal)
		}
	}
}

func TestTheTerminalDecidesWhichCardsOfADailyReviewAndItsPracticeRoundAreTyped(t *testing.T) {
	deck := mixedDeck()
	for _, tt := range answersAndTerminals {
		r := NewDailyReview(deck, dueProgress(deck, 3, march(5)), march(5), len(deck), tt.answer, rand.NewPCG(1, 2))
		r.InTerminal(tt.terminal)
		missed := map[string]bool{}
		dealt := 0

		answerAll := func(stage string) {
			for !r.Done() {
				card, _ := r.Current()
				dealt++
				if got, want := r.AnsweredByTyping(), typedWhere(tt.answer, tt.terminal, card); got != want {
					t.Fatalf("Answer %s in %v: %q, %s, is answered by typing: %v, want %v",
						tt.answer, tt.terminal, card.Keys, stage, got, want)
				}
				switch {
				case missed[card.Keys]:
					r.AnswerByFlipping()
					r.Flip()
					r.Grade(true)
				case r.AnsweredByTyping():
					typeInto(r, "z")
					r.Next()
				default:
					r.Flip()
					r.Grade(false)
				}
				missed[card.Keys] = true
			}
		}
		answerAll("a Due card or its re-queue")
		r.PullNextRation()
		answerAll("a New card of a pulled Ration or its re-queue")
		if want := 2 * len(deck); dealt != want {
			t.Errorf("setup: Answer %s in %v dealt %d cards, want %d", tt.answer, tt.terminal, dealt, want)
		}

		practice := r.PracticeTodaysKeys()
		practised := 0
		for !practice.Done() {
			card, _ := practice.Current()
			practised++
			if got, want := practice.AnsweredByTyping(), typedWhere(tt.answer, tt.terminal, card); got != want {
				t.Fatalf("Answer %s in %v: practice card %q is answered by typing: %v, want %v",
					tt.answer, tt.terminal, card.Keys, got, want)
			}
			practice.AnswerByFlipping()
			practice.Flip()
			practice.Grade(true)
		}
		if want := len(deck) - 3; practised != want {
			t.Errorf("setup: Answer %s in %v practised %d cards, want the %d of Today's keys", tt.answer, tt.terminal, practised, want)
		}
	}
}

// flippingDeck is a Deck of eleven cards: three whose keys need the kitty
// keyboard protocol and three no terminal can type.
func flippingDeck() Deck {
	return Deck{
		normal("dd"),
		normal("<C-w>s"),
		normal("f{char}"),
		normal("H", "<A-h>"),
		normal("<Esc>", "<C-c>"),
		normal("<C-i>", "<Tab>"),
		normal("<C-/>"),
		normal("<A-j>"),
		normal("<C-c>"),
		normal("<D-s>"),
		normal("<Plug>(surround)"),
	}
}

func TestCoreCountsTheCardsOfADeckThatFlipInATerminal(t *testing.T) {
	deck := flippingDeck()

	if got, want := CardsThatFlip(deck, AnswerType, FirstSideDescription, TerminalClassic), 6; got != want {
		t.Errorf("%d cards flip in %v, want %d: the three that need the protocol and the three no terminal can type", got, TerminalClassic, want)
	}
	if got, want := CardsThatFlip(deck, AnswerType, FirstSideDescription, TerminalKitty), 3; got != want {
		t.Errorf("%d cards flip in %v, want %d: the three no terminal can type", got, TerminalKitty, want)
	}
	if got := CardsThatFlip(Deck{}, AnswerType, FirstSideDescription, TerminalClassic); got != 0 {
		t.Errorf("%d cards of an empty Deck flip, want 0", got)
	}
}

func TestTheCardsThatFlipAreTheOnesShownDescriptionFirstThatCannotBeTyped(t *testing.T) {
	deck := flippingDeck()
	cases := []struct {
		answer Answer
		first  FirstSide
		want   int
		why    string
	}{
		{AnswerType, FirstSideDescription, 6, "every card shows its description side first"},
		{AnswerType, FirstSideRandom, 6, "each of them flips whenever it comes up description side first"},
		{AnswerType, FirstSideKeys, 0, "no card is typed keys side first, so none falls back"},
		{AnswerFlip, FirstSideDescription, 0, "no card is typed, so none falls back"},
		{AnswerFlip, FirstSideRandom, 0, "no card is typed, so none falls back"},
	}
	for _, tc := range cases {
		if got := CardsThatFlip(deck, tc.answer, tc.first, TerminalClassic); got != tc.want {
			t.Errorf("Answer %s, First side %s: %d cards flip in %v, want %d: %s", tc.answer, tc.first, got, TerminalClassic, tc.want, tc.why)
		}
	}
}

func TestTheUserIsWarnedOfCardsThatFlipOnlyWhereTheTerminalLacksTheProtocol(t *testing.T) {
	deck := flippingDeck()
	cases := []struct {
		answer   Answer
		first    FirstSide
		terminal Terminal
		want     int
	}{
		{AnswerType, FirstSideDescription, TerminalClassic, 6},
		{AnswerType, FirstSideRandom, TerminalClassic, 6},
		{AnswerType, FirstSideKeys, TerminalClassic, 0},
		{AnswerFlip, FirstSideDescription, TerminalClassic, 0},
		{AnswerType, FirstSideDescription, TerminalKitty, 0},
		{AnswerType, FirstSideRandom, TerminalKitty, 0},
	}
	for _, tc := range cases {
		if got := FlipWarning(deck, tc.answer, tc.first, tc.terminal); got != tc.want {
			t.Errorf("Answer %s, First side %s in %v: the user is warned of %d cards, want %d", tc.answer, tc.first, tc.terminal, got, tc.want)
		}
	}
}

func TestTheCountOfCardsThatFlipIsTheNumberADrillFlips(t *testing.T) {
	deck := mixedDeck()
	for _, terminal := range []Terminal{TerminalClassic, TerminalKitty} {
		run := NewDeckRun(deck, rand.NewPCG(1, 2), FirstSideDescription, AnswerType)
		run.InTerminal(terminal)
		flipped := 0
		for !run.Done() {
			if !run.AnsweredByTyping() {
				flipped++
			}
			run.AnswerByFlipping()
			run.Flip()
			run.Grade(true)
		}
		if got := CardsThatFlip(deck, AnswerType, FirstSideDescription, terminal); got != flipped {
			t.Errorf("core counts %d cards that flip in %v, but a Deck Run flipped %d", got, terminal, flipped)
		}
	}
}
