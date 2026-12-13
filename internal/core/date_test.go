package core

import (
	"testing"
	"time"
)

func TestDateAddDaysCrossesMonthAndYearBoundaries(t *testing.T) {
	cases := []struct {
		from Date
		days int
		want Date
	}{
		{NewDate(2026, time.December, 13), 1, NewDate(2026, time.December, 14)},
		{NewDate(2026, time.December, 30), 2, NewDate(2027, time.January, 1)},
		{NewDate(2028, time.February, 28), 2, NewDate(2028, time.March, 1)},
		{NewDate(2026, time.March, 1), 16, NewDate(2026, time.March, 17)},
	}
	for _, c := range cases {
		if got := c.from.AddDays(c.days); got != c.want {
			t.Errorf("%v + %d days = %v, want %v", c.from, c.days, got, c.want)
		}
	}
}

func TestDateFormatsAndParsesAsISOCalendarDay(t *testing.T) {
	date := NewDate(2026, time.March, 7)
	if got := date.String(); got != "2026-03-07" {
		t.Errorf("String() = %q, want %q", got, "2026-03-07")
	}
	parsed, err := ParseDate("2026-03-07")
	if err != nil || parsed != date {
		t.Errorf("ParseDate(\"2026-03-07\") = %v, %v; want %v, nil", parsed, err, date)
	}
}

func TestParseDateRejectsAnythingButARealCalendarDay(t *testing.T) {
	for _, s := range []string{"", "tomorrow", "2026-02-30", "2026-3-7", "2026-03-07T10:00:00Z"} {
		if _, err := ParseDate(s); err == nil {
			t.Errorf("ParseDate(%q) should error", s)
		}
	}
}

func TestDateOrdering(t *testing.T) {
	earlier, later := NewDate(2026, time.December, 31), NewDate(2027, time.January, 1)
	if !earlier.Before(later) {
		t.Errorf("%v should be before %v", earlier, later)
	}
	if later.Before(earlier) || earlier.Before(earlier) {
		t.Error("Before must be a strict ordering")
	}
}

func TestDateOfTakesTheDayInTheTimesOwnLocation(t *testing.T) {
	zone := time.FixedZone("UTC+2", 2*60*60)
	lateEvening := time.Date(2026, time.December, 13, 23, 30, 0, 0, zone)
	if got, want := DateOf(lateEvening), NewDate(2026, time.December, 13); got != want {
		t.Errorf("DateOf(%v) = %v, want %v", lateEvening, got, want)
	}
}
