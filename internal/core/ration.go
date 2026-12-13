package core

const (
	MinRation  = 5
	MaxRation  = 50
	RationStep = 5
)

// ValidRation reports whether ration is one the user can choose: a step of
// RationStep between MinRation and MaxRation.
func ValidRation(ration int) bool {
	return ration >= MinRation && ration <= MaxRation && ration%RationStep == 0
}

// StepRation moves ration one step up (dir > 0) or down (dir < 0), staying
// within MinRation and MaxRation.
func StepRation(ration, dir int) int {
	switch {
	case dir > 0:
		ration += RationStep
	case dir < 0:
		ration -= RationStep
	}
	return min(max(ration, MinRation), MaxRation)
}
