package core

import "fmt"

// Activity is what a session does, chosen in setup: a Deck Run (shuffled
// deck, each card once, self-graded, missed cards re-queued), Endless Mode (a
// random card forever, no grading, no end), the Daily Review (every Due card,
// then New cards a Ration at a time when the user pulls them, the only
// Activity that touches Progress), or the Reference (a read-only, browsable view of the scoped deck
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

// UsesFirstSide reports whether the Activity is a drill, the only Activities
// that choose which side a card shows first.
func (a Activity) UsesFirstSide() bool {
	return a == ActivityDeckRun || a == ActivityEndless
}

// DealsFirst is the First side the Activity deals its cards on: chosen where
// the Activity uses the setting, and the description side otherwise, as the
// Daily Review always deals it.
func (a Activity) DealsFirst(chosen FirstSide) FirstSide {
	if a.UsesFirstSide() {
		return chosen
	}
	return FirstSideDescription
}

// UsesAnswer reports whether the Activity has cards to answer, by typing or
// by flipping: every Activity but the Reference.
func (a Activity) UsesAnswer() bool { return a != ActivityReference }

// UsesScope reports whether the Activity covers only the selected
// categories; the Daily Review always covers the whole Deck.
func (a Activity) UsesScope() bool { return a != ActivityDailyReview }

// UsesRation reports whether the Activity introduces New cards by the Ration.
func (a Activity) UsesRation() bool { return a == ActivityDailyReview }

// UsesProgress reports whether the Activity reads and changes Progress: only
// the Daily Review does.
func (a Activity) UsesProgress() bool { return a == ActivityDailyReview }

// WithoutProgress is the Activity to start where Progress is out of reach,
// such as a frontend with no Daily Review: a Deck Run in place of an Activity
// that uses Progress, otherwise the Activity itself.
func (a Activity) WithoutProgress() Activity {
	if a.UsesProgress() {
		return ActivityDeckRun
	}
	return a
}
