package core

import "testing"

func TestParseDrillStyle(t *testing.T) {
	for _, s := range []string{"deck-run", "endless"} {
		if got, err := ParseDrillStyle(s); err != nil || got != DrillStyle(s) {
			t.Errorf("ParseDrillStyle(%q) = %v, %v; want %v, nil", s, got, err, s)
		}
	}
	if _, err := ParseDrillStyle("bogus"); err == nil {
		t.Error("ParseDrillStyle(\"bogus\") should error")
	}
}
