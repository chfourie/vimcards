package tui

import (
	"math/rand/v2"
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

func TestHelpCoversTypedAnswersThePauseKeyAndTheSameKeyPairs(t *testing.T) {
	typing := typedDeckRun(findFiles)
	helps := map[string]Screen{
		"opened from pause":             send(typing, "ctrl+c", "?"),
		"opened from the answer screen": send(typedDeckRun(findFiles), "x", "?"),
	}
	for name, help := range helps {
		t.Run(name, func(t *testing.T) {
			shows(t, help,
				"type the keys", "Alternate", "wrong key",
				"ctrl+c", "pause",
				"<C-[>", "<Esc>", "<C-m>", "<CR>",
				"flip the card", "toggle this help",
			)
		})
	}
}

func TestHelpLeavesTypedAnswersOutOfADrillThatTakesNone(t *testing.T) {
	flipping := Model{
		run:  core.NewDeckRun(core.Deck{findFiles}, rand.NewPCG(1, 2), core.FirstSideDescription),
		name: "Deck Run",
	}

	help := send(flipping, "?")

	shows(t, help, "flip the card", "got it", "missed it", "toggle this help")
	hides(t, help, "type the keys", "ctrl+c", "<C-[>")
}
