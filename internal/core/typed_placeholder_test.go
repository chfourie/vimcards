package core

import "testing"

// typing is one Typed answer in a table: the keys typed, each one key press
// in card notation, and the outcome they come to.
type typing struct {
	keys []string
	want Outcome
}

func typed(want Outcome, keys ...string) typing { return typing{keys: keys, want: want} }

// checkTypings types each answer on a fresh showing of card.
func checkTypings(t *testing.T, card Card, typings ...typing) {
	t.Helper()
	for _, typing := range typings {
		run := typedRun(card)
		if !run.AnsweredByTyping() {
			t.Errorf("%s should be answered by typing", card.Keys)
			return
		}
		if got := typeKeys(run, typing.keys...); got != typing.want {
			t.Errorf("typing %v for %s %v is %v, want %v", typing.keys, card.Keys, card.Alternates, got, typing.want)
		}
	}
}

func TestAnySingleCharacterAnswersACharPlaceholder(t *testing.T) {
	checkTypings(t, normal("f{char}"),
		typed(OutcomePending, "f"),
		typed(OutcomeGotIt, "f", "x"),
		typed(OutcomeGotIt, "f", "X"),
		typed(OutcomeGotIt, "f", "5"),
		typed(OutcomeGotIt, "f", "{"),
		typed(OutcomeGotIt, "f", "<"),
		typed(OutcomeGotIt, "f", "é"),
		typed(OutcomeGotIt, "f", "<Space>"),
		typed(OutcomeMissedIt, "x"),
	)
}

func TestAKeyThatTypesNoCharacterDoesNotAnswerACharPlaceholder(t *testing.T) {
	for _, special := range []string{"<Esc>", "<C-[>", "<CR>", "<Tab>", "<BS>", "<C-w>", "<A-j>", "<Up>", "<F5>"} {
		checkTypings(t, normal("f{char}"), typed(OutcomeMissedIt, "f", special))
	}
}

func TestOnlyALetterOfItsRangeAnswersARangePlaceholder(t *testing.T) {
	checkTypings(t, normal("m{a-z}"),
		typed(OutcomeGotIt, "m", "a"),
		typed(OutcomeGotIt, "m", "q"),
		typed(OutcomeGotIt, "m", "z"),
		typed(OutcomeMissedIt, "m", "A"),
		typed(OutcomeMissedIt, "m", "5"),
		typed(OutcomeMissedIt, "m", "'"),
		typed(OutcomeMissedIt, "m", "é"),
		typed(OutcomeMissedIt, "m", "<Space>"),
		typed(OutcomeMissedIt, "m", "<C-a>"),
	)
	checkTypings(t, normal("m{A-Z}"),
		typed(OutcomeGotIt, "m", "A"),
		typed(OutcomeGotIt, "m", "Q"),
		typed(OutcomeGotIt, "m", "Z"),
		typed(OutcomeMissedIt, "m", "a"),
		typed(OutcomeMissedIt, "m", "5"),
		typed(OutcomeMissedIt, "m", "<S-Tab>"),
	)
}

func TestAnyRegisterNameAnswersARegPlaceholder(t *testing.T) {
	card := normal(`"{reg}p`)
	for _, register := range []string{"a", "z", "A", "Z", "0", "9", `"`, "-", "_", "*", "+", "/", ":", ".", "%", "#", "="} {
		checkTypings(t, card, typed(OutcomePending, `"`, register), typed(OutcomeGotIt, `"`, register, "p"))
	}
	for _, notARegister := range []string{"!", "(", "<Space>", "<Esc>", "<CR>", "<C-r>", "é"} {
		checkTypings(t, card, typed(OutcomeMissedIt, `"`, notARegister))
	}
}

func TestAnyMarkNameAnswersAMarkPlaceholder(t *testing.T) {
	card := normal("`{mark}")
	for _, mark := range []string{"a", "z", "A", "Z", "0", "9", "`", "'", `"`, "[", "]", "<", ">", "^", ".", "(", ")", "{", "}"} {
		checkTypings(t, card, typed(OutcomeGotIt, "`", mark))
	}
	for _, notAMark := range []string{"!", "-", "<Space>", "<Esc>", "<CR>", "<C-o>", "é"} {
		checkTypings(t, card, typed(OutcomeMissedIt, "`", notAMark))
	}
}
