package core

import "testing"

func TestParseLayout(t *testing.T) {
	for _, s := range []string{"flat", "two-pane"} {
		if got, err := ParseLayout(s); err != nil || got != Layout(s) {
			t.Errorf("ParseLayout(%q) = %v, %v; want %v, nil", s, got, err, s)
		}
	}
	if _, err := ParseLayout("bogus"); err == nil {
		t.Error("ParseLayout(\"bogus\") should error")
	}
}

func TestLayoutToggle(t *testing.T) {
	if got := LayoutFlat.Toggle(); got != LayoutTwoPane {
		t.Errorf("LayoutFlat.Toggle() = %q, want %q", got, LayoutTwoPane)
	}
	if got := LayoutTwoPane.Toggle(); got != LayoutFlat {
		t.Errorf("LayoutTwoPane.Toggle() = %q, want %q", got, LayoutFlat)
	}
}
