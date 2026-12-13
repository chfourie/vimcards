package core

// matcher grades a Typed answer key by key against a card's canonical
// combination and every Alternate at once.
type matcher struct {
	// fitting holds how far the answer has come through each combination
	// the keys typed so far fit.
	fitting []fit
}

// fit is how far a Typed answer has come through one combination its keys
// fit so far.
type fit struct {
	remaining []step
	// repeating says the first remaining step repeats and has been typed at
	// least once, so the next key may answer it again or the step after it.
	repeating bool
}

// newMatcher starts a Typed answer to card in terminal. It returns nil when
// the card cannot be answered by typing there: its canonical combination
// cannot be read as keys to press, or has a key the terminal does not
// report. An Alternate that cannot be typed is not matched.
func newMatcher(card Card, terminal Terminal) *matcher {
	canonical, ok := terminal.typeable(card.Keys)
	if !ok {
		return nil
	}
	fitting := []fit{{remaining: canonical}}
	for _, alternate := range card.Alternates {
		if steps, ok := terminal.typeable(alternate); ok {
			fitting = append(fitting, fit{remaining: steps})
		}
	}
	return &matcher{fitting: fitting}
}

// press takes typed, one key press in card notation, as the next key of the
// answer: got it when it completes a combination, missed it when it fits
// none, pending otherwise.
func (m *matcher) press(typed string) Outcome {
	pressed := readKey(typed)
	var fitting []fit
	for _, before := range m.fitting {
		for _, after := range before.after(pressed) {
			if after.complete() {
				return OutcomeGotIt
			}
			fitting = append(fitting, after)
		}
	}
	m.fitting = fitting
	if len(fitting) == 0 {
		return OutcomeMissedIt
	}
	return OutcomePending
}

// after is every way the answer can stand once pressed is typed: none when
// the key does not fit, two when it may either repeat a step or move past
// it.
func (f fit) after(pressed key) []fit {
	var after []fit
	steps := f.remaining
	if f.repeating {
		if steps[0].takes(pressed) {
			after = append(after, f)
		}
		steps = steps[1:]
	}
	switch {
	case len(steps) == 0 || !steps[0].takes(pressed):
	case steps[0].repeats:
		after = append(after, fit{remaining: steps, repeating: true})
	default:
		after = append(after, fit{remaining: steps[1:]})
	}
	return after
}

func (f fit) complete() bool {
	return len(f.remaining) == 0 || f.repeating && len(f.remaining) == 1
}
