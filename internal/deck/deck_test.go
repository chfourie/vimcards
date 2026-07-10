package deck

import "testing"

// The embedded deck must parse and every card must pass validation.
func TestSampleDeckIsValid(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatalf("embedded sample deck is invalid: %v", err)
	}
	if len(d) < 15 {
		t.Errorf("sample deck has %d cards, want at least 15", len(d))
	}
}
