package core

// AnswerByFlipping switches the current card to flipping for this showing:
// the keys typed so far are dropped ungraded and the card is Self-graded
// once flipped. It is the way out for a card whose keys never reach
// vimcards. The card is answered by typing again the next time it is dealt.
// A Typed answer that has reached its outcome stands.
func (t *typedAnswering) AnswerByFlipping() {
	if t.answer.Outcome == OutcomePending {
		t.showNothing()
	}
}
