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

// categoryFlags collects a repeatable -cat flag into a category scope, e.g.
// -cat "visual mode" -cat "windows/panes".
type categoryFlags []string

func (c *categoryFlags) String() string { return fmt.Sprint([]string(*c)) }

func (c *categoryFlags) Set(value string) error {
	*c = append(*c, value)
	return nil
}

func main() {
	firstFlag := flag.String("first", "description",
		"first side to present each card on: description, keys, or random")
	endlessFlag := flag.Bool("endless", false,
		"run Endless Mode: a random card forever, with repeats, instead of a Deck Run")
	var catFlags categoryFlags
	flag.Var(&catFlags, "cat",
		"restrict the drill to a category; repeatable to union categories (default: whole deck)")
	flag.Parse()

	firstSide, err := core.ParseFirstSide(*firstFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: %v\n", err)
		os.Exit(1)
	}

	configDir, err := deck.ConfigDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: %v\n", err)
		os.Exit(1)
	}

	d, deckPath, seeded, err := deck.Load(configDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: %v\n", err)
		os.Exit(1)
	}
	if seeded {
		fmt.Printf("vimcards: created your deck at %s\n", deckPath)
	}

	d, err = core.Scope(d, catFlags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: %v\n", err)
		os.Exit(1)
	}

	src := rand.NewPCG(rand.Uint64(), rand.Uint64())

	var model tea.Model
	if *endlessFlag {
		model = tui.NewEndless(core.NewEndlessRun(d, src, firstSide))
	} else {
		model = tui.New(core.NewDeckRun(d, src, firstSide))
	}

	program := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: %v\n", err)
		os.Exit(1)
	}
}
