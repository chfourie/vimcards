package tui

import (
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

func TestTheAnswerScreenShowsTheFullCombinationWithItsPlaceholders(t *testing.T) {
	substitute := core.Card{
		Mode:        core.ModeNormal,
		Description: "Substitute in every line",
		Keys:        ":%s/{pattern}/{replacement}/g",
		Alternates:  []string{":1,$s/{pattern}/{replacement}/g"},
	}
	typing := send(typedDeckRun(substitute), ":", "%", "s")
	shows(t, typing, "Substitute in every line", ":%s")
	hides(t, typing, "{pattern}", "flip")

	answered := send(typing, "/")

	shows(t, answered, "got it", "you typed", ":%s/{pattern}/{replacement}/g", ":1,$s/{pattern}/{replacement}/g")
}

func TestACardWithAOneKeyPlaceholderIsTypedOnTheTypingScreen(t *testing.T) {
	findChar := core.Card{Mode: core.ModeNormal, Description: "Jump to a character", Keys: "f{char}"}

	answered := send(typedDeckRun(findChar), "f", " ")

	shows(t, answered, "got it", "f<Space>", "f{char}")
}
