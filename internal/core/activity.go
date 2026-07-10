package core

import "fmt"

// Activity is what a session does, chosen in setup: a Deck Run (shuffled
// deck, each card once, self-graded, missed cards re-queued) or Endless Mode
// (a random card forever, no grading, no end). The umbrella term formerly
// called "drill style".
type Activity string

const (
	ActivityDeckRun Activity = "deck-run"
	ActivityEndless Activity = "endless"
)

// ParseActivity validates an Activity setting from user input (e.g. a
// persisted settings file), returning a descriptive error for anything
// outside deck-run or endless.
func ParseActivity(s string) (Activity, error) {
	switch Activity(s) {
	case ActivityDeckRun, ActivityEndless:
		return Activity(s), nil
	default:
		return "", fmt.Errorf("unknown activity %q (valid: deck-run, endless)", s)
	}
}
