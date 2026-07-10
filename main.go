// vimcards is a flashcard drill tool for learning Vim & Neovim keys.
// Running it starts a Deck Run over the embedded sample deck in the TUI.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/chfourie/vimcards/internal/core"
	"github.com/chfourie/vimcards/internal/deck"
	"github.com/chfourie/vimcards/internal/tui"
)

func main() {
	firstFlag := flag.String("first", "description",
		"first side to present each card on: description, keys, or random")
	flag.Parse()

	firstSide, err := core.ParseFirstSide(*firstFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: %v\n", err)
		os.Exit(1)
	}

	d, err := deck.Sample()
	if err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: %v\n", err)
		os.Exit(1)
	}

	run := core.NewDeckRun(d, rand.NewPCG(rand.Uint64(), rand.Uint64()), firstSide)

	program := tea.NewProgram(tui.New(run), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: %v\n", err)
		os.Exit(1)
	}
}
