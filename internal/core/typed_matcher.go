package core

// matcher grades a Typed answer key by key against a card's canonical
// combination and every Alternate at once.
type matcher struct {
	// remaining holds, for each combination the keys typed so far fit, the
	// steps still to type.
	remaining [][]step
}

// newMatcher starts a Typed answer to card. It reports false when the card
// cannot be answered by typing because its canonical combination cannot be
// read as keys to press. An Alternate that cannot be read is not matched.
func newMatcher(card Card) (m *matcher, typeable bool) {
	canonical, ok := readCombination(card.Keys)
	if !ok {
		return nil, false
	}
	remaining := [][]step{canonical}
	for _, alternate := range card.Alternates {
		if steps, ok := readCombination(alternate); ok {
			remaining = append(remaining, steps)
		}
	}
	return &matcher{remaining: remaining}, true
}

// press takes typed, one key press in card notation, as the next key of the
// answer: got it when it completes a combination, missed it when it fits
// none, pending otherwise.
func (m *matcher) press(typed string) Outcome {
	pressed := readKey(typed)
	var fitting [][]step
	for _, steps := range m.remaining {
		if !steps[0].takes(pressed) {
			continue
		}
		if len(steps) == 1 {
			return OutcomeGotIt
		}
		fitting = append(fitting, steps[1:])
	}
	m.remaining = fitting
	if len(fitting) == 0 {
		return OutcomeMissedIt
	}
	return OutcomePending
}
