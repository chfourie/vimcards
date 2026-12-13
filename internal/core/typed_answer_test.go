package core

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// typedRun is a description-first Deck Run over cards that takes Typed
// answers.
func typedRun(cards ...Card) *DeckRun {
	run := NewDeckRun(Deck(cards), rand.NewPCG(1, 2), FirstSideDescription)
	run.TakeTypedAnswers()
	return run
}

// typeKeys types keys, each one key press in card notation, as the answer to
// the run's current card and reports where the answer stands.
func typeKeys(run *DeckRun, keys ...string) Outcome {
	outcome := run.TypedAnswer().Outcome
	for _, key := range keys {
		outcome = run.TypeKey(key)
	}
	return outcome
}

func normal(keys string, alternates ...string) Card {
	return Card{Mode: ModeNormal, Description: "what " + keys + " does", Keys: keys, Alternates: alternates}
}

func TestTypingACardsCanonicalCombinationIsGotIt(t *testing.T) {
	run := typedRun(normal("dd"))

	if !run.AnsweredByTyping() {
		t.Fatal("a description-first card with plain keys should be answered by typing")
	}
	if got := typeKeys(run, "d"); got != OutcomePending {
		t.Fatalf("after the first d of dd the answer is %v, want pending", got)
	}
	if got := typeKeys(run, "d"); got != OutcomeGotIt {
		t.Fatalf("after dd the answer is %v, want got it", got)
	}
	if card, ok := run.Current(); !ok || card.Keys != "dd" || run.VisibleSide() != SideKeys {
		t.Fatalf("after a Typed answer the run should show the card's keys side until the user moves on")
	}

	run.Next()
	if !run.Done() {
		t.Error("a run whose only card was got should be done once the user moves on")
	}
	if run.Requeued() != 0 {
		t.Errorf("a card that was got was re-queued %d times", run.Requeued())
	}
}

func TestTypingAnyAlternateIsGotIt(t *testing.T) {
	for _, alternate := range [][]string{{"d", "l"}, {"D"}} {
		run := typedRun(normal("x", "dl", "D"))

		if got := typeKeys(run, alternate...); got != OutcomeGotIt {
			t.Errorf("typing the Alternate %v is %v, want got it", alternate, got)
		}
	}
}

func TestTheFirstWrongKeyIsAMissWithNoSecondTry(t *testing.T) {
	run := typedRun(normal("dd"))

	if got := typeKeys(run, "d", "w"); got != OutcomeMissedIt {
		t.Fatalf("typing dw for dd is %v, want missed it", got)
	}
	if got := typeKeys(run, "d", "d"); got != OutcomeMissedIt {
		t.Errorf("typing dd after the miss is %v, want it to stay missed", got)
	}
	if got, want := run.TypedAnswer().Typed, []string{"d", "w"}; !slices.Equal(got, want) {
		t.Errorf("typed keys are %v, want %v: keys after the outcome are not part of the answer", got, want)
	}
}

func TestATypedMissIsRequeuedUntilEveryCardHasBeenGotOnce(t *testing.T) {
	run := typedRun(normal("a"), normal("b"), normal("c"))
	first, _ := run.Current()

	typeKeys(run, "z")
	if card, _ := run.Current(); card.Keys != first.Keys || run.VisibleSide() != SideKeys {
		t.Fatalf("after a miss the run shows %q on its %s side, want the keys side of the missed card %q",
			card.Keys, run.VisibleSide(), first.Keys)
	}
	run.Next()

	var dealt []string
	for !run.Done() {
		card, _ := run.Current()
		dealt = append(dealt, card.Keys)
		typeKeys(run, card.Keys)
		run.Next()
		if len(dealt) > 100 {
			t.Fatal("run never ended")
		}
	}

	if len(dealt) != 3 || dealt[2] != first.Keys {
		t.Errorf("after missing %q the run dealt %v, want the other two cards and then %q again", first.Keys, dealt, first.Keys)
	}
	if run.Requeued() != 1 {
		t.Errorf("Requeued() = %d, want 1", run.Requeued())
	}
}

func TestSpecialKeysAreTypedAsOneKey(t *testing.T) {
	run := typedRun(normal("<C-w>s"))

	if got := typeKeys(run, "<C-w>"); got != OutcomePending {
		t.Fatalf("after <C-w> of <C-w>s the answer is %v, want pending", got)
	}
	if got := typeKeys(run, "s"); got != OutcomeGotIt {
		t.Errorf("after <C-w>s the answer is %v, want got it", got)
	}
}

func TestCtrlOpenBracketIsEscAndCtrlMIsCR(t *testing.T) {
	sameKey := []struct{ card, typed string }{
		{"<Esc>", "<C-[>"},
		{"<C-[>", "<Esc>"},
		{"<CR>", "<C-m>"},
		{"<C-m>", "<CR>"},
	}
	for _, tc := range sameKey {
		if got := typeKeys(typedRun(normal(tc.card)), tc.typed); got != OutcomeGotIt {
			t.Errorf("typing %s for a %s card is %v, want got it", tc.typed, tc.card, got)
		}
	}
}

func TestTabIsNotCtrlIAndBackspaceIsNotCtrlHUnlessListedAsAnAlternate(t *testing.T) {
	apart := []struct{ card, typed string }{
		{"<C-i>", "<Tab>"},
		{"<Tab>", "<C-i>"},
		{"<C-h>", "<BS>"},
		{"<BS>", "<C-h>"},
	}
	for _, tc := range apart {
		if got := typeKeys(typedRun(normal(tc.card)), tc.typed); got != OutcomeMissedIt {
			t.Errorf("typing %s for a %s card is %v, want missed it", tc.typed, tc.card, got)
		}
		if got := typeKeys(typedRun(normal(tc.card, tc.typed)), tc.typed); got != OutcomeGotIt {
			t.Errorf("typing %s for a %s card listing it as an Alternate is %v, want got it", tc.typed, tc.card, got)
		}
	}
}

func TestSpaceAnswersLeader(t *testing.T) {
	run := typedRun(normal("<leader>ff"))

	if got := typeKeys(run, "<Space>", "f", "f"); got != OutcomeGotIt {
		t.Errorf("typing <Space>ff for <leader>ff is %v, want got it", got)
	}
}

func TestMatchingIsExactIncludingCase(t *testing.T) {
	if got := typeKeys(typedRun(normal("G")), "g"); got != OutcomeMissedIt {
		t.Errorf("typing g for G is %v, want missed it", got)
	}
	if got := typeKeys(typedRun(normal("gg")), "G"); got != OutcomeMissedIt {
		t.Errorf("typing G for gg is %v, want missed it", got)
	}
}

func TestTypedKeysAreKeptInCardNotationAsTheyWereTyped(t *testing.T) {
	run := typedRun(normal("<leader><Esc>x"))

	typeKeys(run, "<Space>", "<C-[>", "x")

	if got, want := run.TypedAnswer().Typed, []string{"<Space>", "<C-[>", "x"}; !slices.Equal(got, want) {
		t.Errorf("typed keys are %v, want %v", got, want)
	}
}

// selfGrades fails the test unless the run's current card is answered the
// way every card was before Typed answers: flipped, then Self-graded.
func selfGrades(t *testing.T, run *DeckRun, why string) {
	t.Helper()
	card, _ := run.Current()
	if run.AnsweredByTyping() {
		t.Fatalf("%s: %q is answered by typing, want by flipping", why, card.Keys)
	}
	typeKeys(run, "z")
	if answer := run.TypedAnswer(); len(answer.Typed) != 0 || answer.Outcome != OutcomePending || run.VisibleSide() != run.CurrentSide() {
		t.Fatalf("%s: typing a key on %q changed the card, want it left alone", why, card.Keys)
	}
	run.Flip()
	if !run.Flipped() {
		t.Fatalf("%s: %q did not flip", why, card.Keys)
	}
	run.Grade(true)
	if !run.Done() {
		t.Fatalf("%s: %q was not Self-graded", why, card.Keys)
	}
}

func TestACardWithAPlaceholderStillFlips(t *testing.T) {
	for _, keys := range []string{"f{char}", "d{motion}", "{count}gg", `"{reg}p`, ":e {file}", "q{a-z}"} {
		selfGrades(t, typedRun(normal(keys)), "a card with a placeholder")
	}
}

func TestACardShownKeysSideFirstStillFlips(t *testing.T) {
	run := NewDeckRun(Deck{normal("dd")}, rand.NewPCG(1, 2), FirstSideKeys)
	run.TakeTypedAnswers()

	selfGrades(t, run, "a card shown keys side first")
}

func TestARunThatDoesNotTakeTypedAnswersFlipsEveryCard(t *testing.T) {
	run := NewDeckRun(Deck{normal("dd")}, rand.NewPCG(1, 2), FirstSideDescription)

	selfGrades(t, run, "a run that does not take Typed answers")
}

func TestACardAnsweredByTypingCannotBeFlippedOrSelfGraded(t *testing.T) {
	run := typedRun(normal("dd"))

	run.Flip()
	run.Grade(true)

	if run.Flipped() || run.Done() || run.VisibleSide() != SideDescription {
		t.Error("a card answered by typing was flipped or Self-graded")
	}
}

func TestAnAlternateWithAPlaceholderIsNotMatchedButTheCardIsStillTyped(t *testing.T) {
	card := normal("G", "{count}gg")

	if got := typeKeys(typedRun(card), "G"); got != OutcomeGotIt {
		t.Errorf("typing G is %v, want got it", got)
	}
	if got := typeKeys(typedRun(card), "5"); got != OutcomeMissedIt {
		t.Errorf("typing 5 towards the Alternate {count}gg is %v, want missed it", got)
	}
}

func TestBracketsAndBracesAreKeysWhereTheyAreNotNotation(t *testing.T) {
	combinations := map[string][]string{
		"<<":     {"<", "<"},
		">>":     {">", ">"},
		"<C-w><": {"<C-w>", "<"},
		"<C-w>>": {"<C-w>", ">"},
		"<p":     {"<", "p"},
		"{":      {"{"},
		"}":      {"}"},
		"i{":     {"i", "{"},
		"a}":     {"a", "}"},
		"[{":     {"[", "{"},
		"{}":     {"{", "}"},
		"<lt>":   {"<"},
	}
	for combination, keys := range combinations {
		run := typedRun(normal(combination))
		if !run.AnsweredByTyping() {
			t.Errorf("%s should be answered by typing", combination)
			continue
		}
		if got := typeKeys(run, keys[:len(keys)-1]...); got != OutcomePending {
			t.Errorf("typing %v for %s is %v, want pending", keys[:len(keys)-1], combination, got)
		}
		if got := typeKeys(run, keys[len(keys)-1]); got != OutcomeGotIt {
			t.Errorf("typing %v for %s is %v, want got it", keys, combination, got)
		}
	}
}

func TestSpecialKeysAreReadHoweverAPackSpellsThem(t *testing.T) {
	spellings := []struct{ card, typed string }{
		{"<c-w>", "<C-w>"},
		{"<C-W>", "<C-w>"},
		{"<esc>", "<Esc>"},
		{"<ESC>", "<C-[>"},
		{"<Enter>", "<CR>"},
		{"<Return>", "<C-m>"},
		{"<cr>", "<CR>"},
		{"<tab>", "<Tab>"},
		{"<bs>", "<BS>"},
		{"<M-j>", "<A-j>"},
		{"<a-j>", "<A-j>"},
		{"<S-C-x>", "<C-S-x>"},
		{"<s-tab>", "<S-Tab>"},
		{"<c-space>", "<C-Space>"},
		{"<pagedown>", "<PageDown>"},
		{"<UP>", "<Up>"},
		{"<f5>", "<F5>"},
		{"<Leader>", "<Space>"},
		{"<space>", "<Space>"},
		{"<Bar>", "|"},
		{"<Bslash>", `\`},
		{"<C-->", "<C-->"},
		{"<C->>", "<C->>"},
		{"<S-h>", "H"},
		{"<A-S-j>", "<A-J>"},
	}
	for _, tc := range spellings {
		run := typedRun(normal(tc.card))
		if got := typeKeys(run, tc.typed); got != OutcomeGotIt {
			t.Errorf("typing %s for a card spelled %s is %v, want got it", tc.typed, tc.card, got)
		}
	}
}

func TestModifiersAndCaseTellSpecialKeysApart(t *testing.T) {
	apart := []struct{ card, typed string }{
		{"<C-w>", "w"},
		{"<C-w>", "<A-w>"},
		{"<A-j>", "<A-J>"},
		{"<Tab>", "<S-Tab>"},
		{"<CR>", "<S-CR>"},
		{"<C-x>", "<C-S-x>"},
	}
	for _, tc := range apart {
		if got := typeKeys(typedRun(normal(tc.card)), tc.typed); got != OutcomeMissedIt {
			t.Errorf("typing %s for a %s card is %v, want missed it", tc.typed, tc.card, got)
		}
	}
}

func TestASpaceInACombinationIsTheSpaceKey(t *testing.T) {
	run := typedRun(normal(":set nu"))

	if got := typeKeys(run, ":", "s", "e", "t", "<Space>", "n", "u"); got != OutcomeGotIt {
		t.Errorf("typing :set<Space>nu for ':set nu' is %v, want got it", got)
	}
}

func TestACardWhoseKeysCannotBeReadStillFlips(t *testing.T) {
	for _, keys := range []string{"<Plug>(surround)", "<localleader>a", "<ScrollWheelUp>", "<LeftMouse>", "<F99>x"} {
		selfGrades(t, typedRun(normal(keys)), "a card naming a key vimcards does not know")
	}
}

func TestWithARandomFirstSideOnlyTheCardsDealtDescriptionFirstAreTyped(t *testing.T) {
	run := NewDeckRun(testDeck(40), rand.NewPCG(3, 4), FirstSideRandom)
	run.TakeTypedAnswers()
	typed, flipped := 0, 0

	for !run.Done() {
		card, _ := run.Current()
		descriptionFirst := run.CurrentSide() == SideDescription
		if run.AnsweredByTyping() != descriptionFirst {
			t.Fatalf("%q dealt %s side first: answered by typing is %v", card.Keys, run.CurrentSide(), run.AnsweredByTyping())
		}
		if descriptionFirst {
			typed++
			if got := typeKeys(run, strings.Split(card.Keys, "")...); got != OutcomeGotIt {
				t.Fatalf("typing %q is %v, want got it", card.Keys, got)
			}
			run.Next()
		} else {
			flipped++
			run.Flip()
			run.Grade(true)
		}
	}

	if typed == 0 || flipped == 0 {
		t.Errorf("setup: want cards of both kinds, got %d typed and %d flipped", typed, flipped)
	}
}

func TestACardAlreadyFlippedStaysFlippedWhenTheRunStartsTakingTypedAnswers(t *testing.T) {
	run := NewDeckRun(Deck{normal("dd"), normal("yy")}, rand.NewPCG(1, 2), FirstSideDescription)
	run.Flip()

	run.TakeTypedAnswers()

	if run.AnsweredByTyping() || !run.Flipped() {
		t.Fatal("the card on show was already flipped and should stay that way")
	}
	run.Grade(true)
	if !run.AnsweredByTyping() {
		t.Error("the next card should be answered by typing")
	}
}
