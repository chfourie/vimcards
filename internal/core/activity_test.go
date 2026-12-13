package core

import "testing"

func TestParseActivity(t *testing.T) {
	for _, s := range []string{"deck-run", "endless", "daily-review", "reference"} {
		if got, err := ParseActivity(s); err != nil || got != Activity(s) {
			t.Errorf("ParseActivity(%q) = %v, %v; want %v, nil", s, got, err, s)
		}
	}
	if _, err := ParseActivity("bogus"); err == nil {
		t.Error("ParseActivity(\"bogus\") should error")
	}
}

func TestActivityCapabilities(t *testing.T) {
	tests := []struct {
		activity                                       Activity
		usesFirstSide, usesScope, usesRation, progress bool
	}{
		{ActivityDeckRun, true, true, false, false},
		{ActivityEndless, true, true, false, false},
		{ActivityDailyReview, false, false, true, true},
		{ActivityReference, false, true, false, false},
	}
	for _, tt := range tests {
		if got := tt.activity.UsesFirstSide(); got != tt.usesFirstSide {
			t.Errorf("%s.UsesFirstSide() = %v, want %v", tt.activity, got, tt.usesFirstSide)
		}
		if got := tt.activity.UsesScope(); got != tt.usesScope {
			t.Errorf("%s.UsesScope() = %v, want %v", tt.activity, got, tt.usesScope)
		}
		if got := tt.activity.UsesRation(); got != tt.usesRation {
			t.Errorf("%s.UsesRation() = %v, want %v", tt.activity, got, tt.usesRation)
		}
		if got := tt.activity.UsesProgress(); got != tt.progress {
			t.Errorf("%s.UsesProgress() = %v, want %v", tt.activity, got, tt.progress)
		}
	}
}

func TestWithoutProgressFallsBackFromTheDailyReviewToADeckRun(t *testing.T) {
	want := map[Activity]Activity{
		ActivityDeckRun:     ActivityDeckRun,
		ActivityEndless:     ActivityEndless,
		ActivityDailyReview: ActivityDeckRun,
		ActivityReference:   ActivityReference,
	}
	for activity, fallback := range want {
		if got := activity.WithoutProgress(); got != fallback {
			t.Errorf("%s.WithoutProgress() = %s, want %s", activity, got, fallback)
		}
	}
}

func TestTheActivitiesThatDrillUseTheAnswerSetting(t *testing.T) {
	want := map[Activity]bool{
		ActivityDeckRun:     true,
		ActivityEndless:     true,
		ActivityDailyReview: true,
		ActivityReference:   false,
	}
	for activity, uses := range want {
		if got := activity.UsesAnswer(); got != uses {
			t.Errorf("%s.UsesAnswer() = %v, want %v", activity, got, uses)
		}
	}
}

func TestOnlyTheDrillsDealTheChosenFirstSide(t *testing.T) {
	for _, chosen := range []FirstSide{FirstSideDescription, FirstSideKeys, FirstSideRandom} {
		for _, drill := range []Activity{ActivityDeckRun, ActivityEndless} {
			if got := drill.DealsFirst(chosen); got != chosen {
				t.Errorf("%s with First side %s deals %s first, want the chosen side", drill, chosen, got)
			}
		}
		if got := ActivityDailyReview.DealsFirst(chosen); got != FirstSideDescription {
			t.Errorf("the Daily Review with First side %s deals %s first, want description as always", chosen, got)
		}
	}
}
