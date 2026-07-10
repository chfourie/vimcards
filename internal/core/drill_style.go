package core

import "fmt"

// DrillStyle is the drill setting choosing how a session runs: a Deck Run
// (shuffled deck, each card once, self-graded, missed cards re-queued) or
// Endless Mode (a random card forever, no grading, no end).
type DrillStyle string

const (
	StyleDeckRun DrillStyle = "deck-run"
	StyleEndless DrillStyle = "endless"
)

// ParseDrillStyle validates a DrillStyle setting from user input (e.g. a
// persisted settings file), returning a descriptive error for anything
// outside deck-run or endless.
func ParseDrillStyle(s string) (DrillStyle, error) {
	switch DrillStyle(s) {
	case StyleDeckRun, StyleEndless:
		return DrillStyle(s), nil
	default:
		return "", fmt.Errorf("unknown drill style %q (valid: deck-run, endless)", s)
	}
}
