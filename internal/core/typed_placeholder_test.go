package core

import (
	"strings"
	"testing"
)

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
		if got := typeInto(run, typing.keys...); got != typing.want {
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

func TestTabAndEnterAnswerACharPlaceholderAsTheyDoInVim(t *testing.T) {
	for _, card := range []Card{normal("f{char}"), normal("r{char}")} {
		operator := card.Keys[:1]
		checkTypings(t, card,
			typed(OutcomeGotIt, operator, "<Tab>"),
			typed(OutcomeGotIt, operator, "<CR>"),
			typed(OutcomeGotIt, operator, "<C-m>"),
		)
	}
}

func TestAKeyThatTypesNoCharacterDoesNotAnswerACharPlaceholder(t *testing.T) {
	for _, special := range []string{"<Esc>", "<C-[>", "<BS>", "<C-i>", "<C-h>", "<C-w>", "<A-j>", "<S-Tab>", "<S-CR>", "<Up>", "<F5>"} {
		checkTypings(t, normal("f{char}"), typed(OutcomeMissedIt, "f", special))
	}
}

func TestTabAndEnterAnswerNoOtherOneKeyPlaceholder(t *testing.T) {
	for _, card := range []Card{normal(`"{reg}p`), normal("`{mark}"), normal("m{a-z}"), normal("m{A-Z}"), normal("{count}j")} {
		before, _, _ := strings.Cut(card.Keys, "{")
		for _, special := range []string{"<Tab>", "<CR>"} {
			checkTypings(t, card, typed(OutcomeMissedIt, append(keyPresses(before), special)...))
		}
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

func TestOneOrMoreDigitsAnswerACountPlaceholder(t *testing.T) {
	checkTypings(t, normal("{count}gt"),
		typed(OutcomePending, "5"),
		typed(OutcomePending, "5", "g"),
		typed(OutcomeGotIt, "5", "g", "t"),
		typed(OutcomePending, "1", "2", "0"),
		typed(OutcomeGotIt, "1", "2", "0", "g", "t"),
		typed(OutcomeMissedIt, "g"),
		typed(OutcomeMissedIt, "5", "t"),
		typed(OutcomeMissedIt, "5", "g", "5"),
		typed(OutcomeMissedIt, "x"),
		typed(OutcomeMissedIt, "<Space>"),
	)
}

func TestACountThatEndsACombinationIsGotAtItsFirstDigit(t *testing.T) {
	checkTypings(t, normal(":{count}"),
		typed(OutcomePending, ":"),
		typed(OutcomeGotIt, ":", "4"),
		typed(OutcomeMissedIt, ":", "x"),
	)
}

func TestADigitAfterACountMayAnswerTheCountAgainOrThePlaceholderAfterIt(t *testing.T) {
	checkTypings(t, normal("{count}{char}x"),
		typed(OutcomePending, "1", "2", "3"),
		typed(OutcomeGotIt, "1", "2", "x"),
		typed(OutcomeGotIt, "1", "2", "3", "x"),
		typed(OutcomeGotIt, "1", "a", "x"),
		typed(OutcomeMissedIt, "1", "a", "b"),
		typed(OutcomeMissedIt, "a"),
	)
}

func TestAnAlternateWithAPlaceholderIsAnsweredLikeACanonicalCombination(t *testing.T) {
	checkTypings(t, normal("{count}G", "{count}gg", ":{count}"),
		typed(OutcomeGotIt, "4", "2", "G"),
		typed(OutcomePending, "4", "2", "g"),
		typed(OutcomeGotIt, "4", "2", "g", "g"),
		typed(OutcomeGotIt, ":", "4"),
		typed(OutcomeMissedIt, "G"),
		typed(OutcomeMissedIt, "4", "2", "g", "t"),
		typed(OutcomeMissedIt, ":", "G"),
	)
	checkTypings(t, normal("x", "r{char}", "m{a-z}"),
		typed(OutcomeGotIt, "x"),
		typed(OutcomeGotIt, "r", "Q"),
		typed(OutcomeGotIt, "m", "q"),
		typed(OutcomeMissedIt, "m", "Q"),
		typed(OutcomeMissedIt, "r", "<Esc>"),
	)
}

func TestACombinationIsGotOnceTheKeysBeforeItsFirstOpenEndedPlaceholderAreTyped(t *testing.T) {
	checkTypings(t, normal("d{motion}"),
		typed(OutcomeGotIt, "d"),
		typed(OutcomeMissedIt, "c"),
	)
	checkTypings(t, normal("gu{motion}"),
		typed(OutcomePending, "g"),
		typed(OutcomeGotIt, "g", "u"),
		typed(OutcomeMissedIt, "g", "U"),
	)
	checkTypings(t, normal(`"_d{motion}`),
		typed(OutcomePending, `"`, "_"),
		typed(OutcomeGotIt, `"`, "_", "d"),
		typed(OutcomeMissedIt, `"`, "a"),
	)
	checkTypings(t, normal("<{motion}"), typed(OutcomeGotIt, "<"))
	checkTypings(t, normal("<leader>s{pattern}<CR>"),
		typed(OutcomePending, "<Space>"),
		typed(OutcomeGotIt, "<Space>", "s"),
	)
	checkTypings(t, normal(`"{reg}{count}y{motion}`),
		typed(OutcomePending, `"`, "a", "3"),
		typed(OutcomeGotIt, `"`, "a", "3", "y"),
		typed(OutcomeMissedIt, `"`, "a", "y"),
	)
	checkTypings(t, normal("{count}{motion}"),
		typed(OutcomeGotIt, "3"),
		typed(OutcomeMissedIt, "w"),
	)
}

func TestACardWithNothingToTypeBeforeItsOpenEndedPlaceholderIsSelfGraded(t *testing.T) {
	for _, keys := range []string{"{motion}", "{cmd}<CR>", "{file}"} {
		selfGrades(t, typedRun(normal(keys)), "a card that starts with an open-ended placeholder")
	}
}

func TestAnAlternateWithNothingToTypeBeforeItsOpenEndedPlaceholderIsNotMatched(t *testing.T) {
	checkTypings(t, normal("dd", "{motion}d"),
		typed(OutcomePending, "d"),
		typed(OutcomeGotIt, "d", "d"),
		typed(OutcomeMissedIt, "w"),
	)
}
