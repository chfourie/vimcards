package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/chfourie/vimcards/internal/core"
)

const (
	pullNextRationKey      = "m"
	practiseTodaysCardsKey = "r"
)

var todaysKeysScrollBindings = []binding{
	{"j / k", "scroll down / up a line"},
	{"ctrl+d / ctrl+u", "scroll half a page"},
	{"gg / G", "jump to top / bottom"},
}

// updateTodaysKeys handles the keys of the screen a finished Daily Review
// ends on: scrolling the list, practising today's cards, pulling the next
// Ration, help and leaving.
func (m DailyReviewModel) updateTodaysKeys(key string) (Screen, tea.Cmd) {
	jumpTop := pressedGG(&m.pendingG, key)
	total := len(m.todaysKeysLines())
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc", "enter":
		return m.leave()
	case "?":
		m.showHelp = true
	case practiseTodaysCardsKey:
		if m.canPractise() {
			return newPractice(m.review.PracticeTodaysCards(), m), nil
		}
	case pullNextRationKey:
		m.review.PullNextRation()
		m.keysOffset = 0
		return m, nil
	case "j", "down":
		m.keysOffset++
	case "k", "up":
		m.keysOffset--
	case "ctrl+d":
		m.keysOffset += m.todaysKeysHalfPage()
	case "ctrl+u":
		m.keysOffset -= m.todaysKeysHalfPage()
	case "G":
		m.keysOffset = total
	case "g":
		if jumpTop {
			m.keysOffset = 0
		}
	}
	m.keysOffset = clampOffset(m.keysOffset, total, m.todaysKeysViewportHeight())
	return m, nil
}

func (m DailyReviewModel) todaysKeysBindings() []binding {
	bindings := append([]binding{}, todaysKeysScrollBindings...)
	if m.canPractise() {
		bindings = append(bindings, binding{practiseTodaysCardsKey, "practise today's cards again (Progress unchanged)"})
	}
	if !m.review.CaughtUp() {
		bindings = append(bindings, binding{pullNextRationKey, "pull the next Ration of New cards"})
	}
	bindings = append(bindings, binding{"?", "toggle this help"})
	if m.parent != nil {
		return append(bindings, binding{"enter / esc", "back to the menu"}, binding{"q", "quit"})
	}
	return append(bindings, binding{"q / esc / enter", "quit"})
}

func (m DailyReviewModel) canPractise() bool { return len(m.review.TodaysCards()) > 0 }

func (m DailyReviewModel) todaysKeysLines() []string {
	cards := m.review.TodaysKeys()
	if len(cards) == 0 {
		return []string{m.noKeysYetLine()}
	}
	keysW := min(widestKeys(cards), referenceKeysMax)
	lines := make([]string, len(cards))
	for i, card := range cards {
		lines[i] = referenceCardLine(card, keysW, m.width-4, "")
	}
	return lines
}

func (m DailyReviewModel) noKeysYetLine() string {
	if m.review.CaughtUp() {
		return dimStyle.Render("No New cards were introduced today.")
	}
	newCards := " new cards."
	if m.review.NextRationSize() == 1 {
		newCards = " new card."
	}
	return dimStyle.Render("No new keys yet today. Press ") + keysStyle.Render(pullNextRationKey) +
		dimStyle.Render(" to meet "+itoa(m.review.NextRationSize())+newCards)
}

func widestKeys(cards core.Deck) int {
	widest := 0
	for _, card := range cards {
		widest = max(widest, lipgloss.Width(card.Keys))
	}
	return widest
}

// todaysKeysChromeHeight counts the screen's lines around the list: header,
// title, footer and the blank lines between them, plus the optional
// caught-up and save-warning lines.
func (m DailyReviewModel) todaysKeysChromeHeight() int {
	h := 6
	if m.review.CaughtUp() {
		h += 2
	}
	if m.saveErr != nil {
		h += 2
	}
	return h
}

func (m DailyReviewModel) todaysKeysViewportHeight() int {
	if m.height == 0 {
		return len(m.todaysKeysLines())
	}
	return max(1, m.height-m.todaysKeysChromeHeight())
}

func (m DailyReviewModel) todaysKeysHalfPage() int {
	return max(1, m.todaysKeysViewportHeight()/2)
}

func (m DailyReviewModel) todaysKeysView() string {
	cards := m.review.TodaysKeys()
	title := lipgloss.NewStyle().Bold(true).Foreground(goodCol).Render("✓ Today's keys") +
		dimStyle.Render("  ·  "+itoa(len(cards))+" introduced today"+m.dueCardsReviewedNote())

	lines := m.todaysKeysLines()
	body := window(lines, m.keysOffset, m.todaysKeysViewportHeight())

	view := []string{m.header(), "", title, "", body, ""}
	if m.review.CaughtUp() {
		view = append(view, m.caughtUpLine(), "")
	}
	if m.saveErr != nil {
		view = append(view, m.saveWarning(), "")
	}
	view = append(view, m.todaysKeysHint())
	return lipgloss.JoinVertical(lipgloss.Left, view...)
}

func (m DailyReviewModel) dueCardsReviewedNote() string {
	switch reviewed := m.review.DueCardsReviewedToday(); reviewed {
	case 0:
		return ""
	case 1:
		return "  ·  1 Due card reviewed"
	default:
		return "  ·  " + itoa(reviewed) + " Due cards reviewed"
	}
}

func (m DailyReviewModel) caughtUpLine() string {
	line := "All caught up: nothing is Due and no New cards are left in the Deck."
	if next, ok := m.review.NextDue(); ok {
		line += " Next card Due " + next.String() + "."
	}
	return lipgloss.NewStyle().Foreground(goodCol).Render(line)
}

func (m DailyReviewModel) todaysKeysHint() string {
	sep := faintStyle.Render("   ·   ")
	hint := keyHint("j/k", "scroll") + sep
	if m.canPractise() {
		hint += keyHint(practiseTodaysCardsKey, "practise") + sep
	}
	if !m.review.CaughtUp() {
		hint += keyHint(pullNextRationKey, "next Ration") + sep
	}
	return hint + keyHint("?", "help") + sep + doneHint(m.parent != nil)
}
