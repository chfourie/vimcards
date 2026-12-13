package core

import "fmt"

// Activity is what a session does, chosen in setup: a Deck Run (shuffled
// deck, each card once, self-graded, missed cards re-queued), Endless Mode (a
// random card forever, no grading, no end), the Daily Review (every Due card
// plus the day's Ration of New cards, the only Activity that touches
// Progress), or the Reference (a read-only, browsable view of the scoped deck
// — no flipping, grading, or shuffling). The umbrella term formerly called
// "drill style".
type Activity string

const (
	ActivityDeckRun     Activity = "deck-run"
	ActivityEndless     Activity = "endless"
	ActivityDailyReview Activity = "daily-review"
	ActivityReference   Activity = "reference"
)

// ParseActivity validates an Activity setting from user input (e.g. a
// persisted settings file), returning a descriptive error for anything
// outside deck-run, endless, daily-review, or reference.
func ParseActivity(s string) (Activity, error) {
	switch Activity(s) {
	case ActivityDeckRun, ActivityEndless, ActivityDailyReview, ActivityReference:
		return Activity(s), nil
	default:
		return "", fmt.Errorf("unknown activity %q (valid: deck-run, endless, daily-review, reference)", s)
	}
}
