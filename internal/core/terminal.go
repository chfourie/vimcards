package core

import (
	"strings"
	"unicode/utf8"
)

// Terminal is what the terminal vimcards runs in can report of a key press.
// It decides which keys reach vimcards as the key that was pressed, and so
// which cards can take a Typed answer.
type Terminal int

const (
	// TerminalClassic reports key presses the way terminals always have:
	// some keys arrive as another key and some do not arrive at all. A
	// terminal counts as classic until it says otherwise.
	TerminalClassic Terminal = iota
	// TerminalKitty has the kitty keyboard protocol, which reports every key
	// an application can receive.
	TerminalKitty
)

func (t Terminal) String() string {
	if t == TerminalKitty {
		return "a terminal with the kitty keyboard protocol"
	}
	return "a classic terminal"
}

// pauseKey is reserved while a Typed answer is pending: it pauses, so it
// never arrives as answer input.
const pauseKey key = "<C-c>"

// commandModifier is the Command key, which the operating system keeps to
// itself.
const commandModifier = "D"

// classicControlCharacters are the characters a classic terminal reports
// with Ctrl held. Ctrl with i arrives as <Tab>, and Ctrl with any other
// character as something else or not at all.
const classicControlCharacters = "abcdefghjklnopqrstuvwxyz" + `\]^_`

// reports reports whether a press of pressed reaches vimcards from the
// terminal as that key, so that it can be part of a Typed answer.
func (t Terminal) reports(pressed key) bool {
	modifiers, name := pressed.chord()
	switch {
	case pressed == pauseKey, strings.Contains(modifiers, commandModifier):
		return false
	case t == TerminalKitty:
		return true
	}
	switch modifiers {
	case "":
		return true
	case "C":
		return name == "Space" ||
			utf8.RuneCountInString(name) == 1 && strings.Contains(classicControlCharacters, name)
	case "S":
		return name == "Tab"
	default:
		return false
	}
}

// typeable reads a key combination in card notation as the steps to type,
// reporting false for a combination vimcards cannot read or one with a key
// the terminal does not report.
func (t Terminal) typeable(notation string) (steps []step, ok bool) {
	steps, ok = readCombination(notation)
	if !ok {
		return nil, false
	}
	for _, step := range steps {
		if step.fits == nil && !t.reports(step.key) {
			return nil, false
		}
	}
	return steps, true
}

// chord splits a key into the modifiers held with it, as their letters in
// modifierOrder, and the key they modify.
func (k key) chord() (modifiers, name string) {
	spelled := string(k)
	if len(spelled) < 3 || spelled[0] != '<' || spelled[len(spelled)-1] != '>' {
		return "", spelled
	}
	return splitModifiers(spelled[1 : len(spelled)-1])
}

// CardsThatFlip counts the cards of deck that cannot take a Typed answer in
// terminal and so fall back to flipping and Self-grade there, even when the
// Answer setting is type and they show their description side first.
func CardsThatFlip(deck Deck, terminal Terminal) int {
	flip := 0
	for _, card := range deck {
		if _, typeable := terminal.typeable(card.Keys); !typeable {
			flip++
		}
	}
	return flip
}
