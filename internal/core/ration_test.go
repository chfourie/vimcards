package core

import "testing"

func TestStepRationMovesInStepsOfFiveBetweenFiveAndFifty(t *testing.T) {
	cases := []struct{ ration, dir, want int }{
		{15, +1, 20},
		{15, -1, 10},
		{10, -1, 5},
		{5, -1, 5},
		{45, +1, 50},
		{50, +1, 50},
	}
	for _, c := range cases {
		if got := StepRation(c.ration, c.dir); got != c.want {
			t.Errorf("StepRation(%d, %+d) = %d, want %d", c.ration, c.dir, got, c.want)
		}
	}
}

func TestValidRationAcceptsOnlyStepsOfFiveBetweenFiveAndFifty(t *testing.T) {
	for _, ration := range []int{5, 15, 50} {
		if !ValidRation(ration) {
			t.Errorf("ValidRation(%d) = false, want true", ration)
		}
	}
	for _, ration := range []int{0, 4, 12, 55, -5} {
		if ValidRation(ration) {
			t.Errorf("ValidRation(%d) = true, want false", ration)
		}
	}
}
