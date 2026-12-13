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
