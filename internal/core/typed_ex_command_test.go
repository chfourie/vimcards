package core

import (
	"slices"
	"testing"
)

func TestAnExCommandIsGotAtItsLastCharacterWithoutEnter(t *testing.T) {
	checkTypings(t, normal(":w"),
		typed(OutcomePending, ":"),
		typed(OutcomeGotIt, ":", "w"),
		typed(OutcomeMissedIt, ":", "<CR>"),
		typed(OutcomeMissedIt, ":", "q"),
	)
	checkTypings(t, normal(":set nu"),
		typed(OutcomePending, ":", "s", "e", "t", "<Space>", "n"),
		typed(OutcomeGotIt, ":", "s", "e", "t", "<Space>", "n", "u"),
	)
}

func TestEnterIsPartOfAnExCommandOnlyWhereTheCardListsIt(t *testing.T) {
	checkTypings(t, normal(":w<CR>"),
		typed(OutcomePending, ":", "w"),
		typed(OutcomeGotIt, ":", "w", "<CR>"),
		typed(OutcomeGotIt, ":", "w", "<C-m>"),
		typed(OutcomeMissedIt, ":", "w", "q"),
	)
	checkTypings(t, normal(":wq", ":x<CR>"),
		typed(OutcomeGotIt, ":", "w", "q"),
		typed(OutcomePending, ":", "x"),
		typed(OutcomeGotIt, ":", "x", "<CR>"),
	)
}

func TestAnExCommandWithAnOpenEndedPlaceholderIsGotAtTheCharacterBeforeIt(t *testing.T) {
	checkTypings(t, normal(":%s/{pattern}/{replacement}/gc"),
		typed(OutcomePending, ":", "%", "s"),
		typed(OutcomeGotIt, ":", "%", "s", "/"),
		typed(OutcomeMissedIt, ":", "s"),
	)
	checkTypings(t, normal(":saveas {file}"),
		typed(OutcomePending, ":", "s", "a", "v", "e", "a", "s"),
		typed(OutcomeGotIt, ":", "s", "a", "v", "e", "a", "s", "<Space>"),
		typed(OutcomeMissedIt, ":", "s", "a", "v", "e", "a", "s", "<CR>"),
	)
	checkTypings(t, normal(":r !{cmd}"),
		typed(OutcomePending, ":", "r", "<Space>"),
		typed(OutcomeGotIt, ":", "r", "<Space>", "!"),
	)
}

func TestAnExCommandAndItsLongerAlternateAreBothGotWhileTheOtherIsStillPending(t *testing.T) {
	edit := normal(":e {file}", ":edit {file}")
	checkTypings(t, edit,
		typed(OutcomePending, ":", "e"),
		typed(OutcomeGotIt, ":", "e", "<Space>"),
		typed(OutcomePending, ":", "e", "d", "i", "t"),
		typed(OutcomeGotIt, ":", "e", "d", "i", "t", "<Space>"),
		typed(OutcomeMissedIt, ":", "e", "x"),
		typed(OutcomeMissedIt, ":", "e", "d", "<Space>"),
	)
	global := normal(":g/{pattern}/{cmd}", ":global/{pattern}/{cmd}")
	checkTypings(t, global,
		typed(OutcomeGotIt, ":", "g", "/"),
		typed(OutcomePending, ":", "g", "l", "o", "b", "a", "l"),
		typed(OutcomeGotIt, ":", "g", "l", "o", "b", "a", "l", "/"),
		typed(OutcomeMissedIt, ":", "g", "!"),
	)
}

func TestACombinationThatCompletesEarlyIsGotEvenThoughALongerOneStillFits(t *testing.T) {
	checkTypings(t, normal(":noh", ":nohlsearch"),
		typed(OutcomeGotIt, ":", "n", "o", "h"),
	)
	checkTypings(t, normal(":nohlsearch", ":noh"),
		typed(OutcomeGotIt, ":", "n", "o", "h"),
	)
	checkTypings(t, normal("dd", "d{motion}"),
		typed(OutcomeGotIt, "d"),
	)
	checkTypings(t, normal("x", "dl", "d{motion}"),
		typed(OutcomeGotIt, "x"),
		typed(OutcomeGotIt, "d"),
		typed(OutcomeMissedIt, "l"),
	)
	checkTypings(t, normal("{count}gg", "{count}", "{count}G"),
		typed(OutcomeGotIt, "7"),
	)
}

func TestTheKeysOfAnOpenEndedAnswerAreKeptUpToTheKeyThatCompletedIt(t *testing.T) {
	run := typedRun(normal(":e {file}", ":edit {file}"))

	typeKeys(run, ":", "e", "<Space>", "f", "o", "o", "<CR>")

	answer := run.TypedAnswer()
	if got, want := answer.Typed, []string{":", "e", "<Space>"}; !slices.Equal(got, want) || answer.Outcome != OutcomeGotIt {
		t.Errorf("the answer is %v after %v, want got it after %v", answer.Outcome, got, want)
	}
	if card, _ := run.Current(); run.VisibleSide() != SideKeys || card.Keys != ":e {file}" {
		t.Errorf("after the answer the run shows the %s side of %q, want the keys side of the full :e {file}", run.VisibleSide(), card.Keys)
	}
}
