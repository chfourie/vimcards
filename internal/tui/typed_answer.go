package tui

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/chfourie/vimcards/internal/core"
)

var (
	missCol = adaptiveColor{Light: "#DC2626", Dark: "#F38BA8"}

	gotItStyle    = lipgloss.NewStyle().Bold(true).Foreground(goodCol)
	missedItStyle = lipgloss.NewStyle().Bold(true).Foreground(missCol)
)

// typingFace renders the typing screen's card: the description side over
// the keys typed so far, with nothing to say how many are still to come.
func typingFace(card core.Card, typed []string) string {
	echo := faintStyle.Render("type the keys")
	if len(typed) > 0 {
		echo = keysStyle.Render(strings.Join(typed, ""))
	}
	return lipgloss.JoinVertical(lipgloss.Center,
		descriptionFace(card),
		"",
		echo,
	)
}

// answerFace renders the answer screen's card: the full keys side over how
// the Typed answer came out and what was typed.
func answerFace(card core.Card, answer core.TypedAnswer) string {
	verdict := missedItStyle.Render("✗ missed it")
	if answer.Outcome == core.OutcomeGotIt {
		verdict = gotItStyle.Render("✓ got it")
	}
	return lipgloss.JoinVertical(lipgloss.Center,
		keysFace(card),
		"",
		verdict+faintStyle.Render("   ·   ")+dimStyle.Render("you typed ")+descStyle.Render(strings.Join(answer.Typed, "")),
	)
}
