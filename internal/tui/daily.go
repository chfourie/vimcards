package tui

import (
	"math/rand/v2"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/chfourie/vimcards/internal/core"
)

// DailyReviewIO is the outside world a Daily Review reaches for: the current
// calendar date and the stored Progress. Core reads neither, so the frontend
// is handed both.
type DailyReviewIO struct {
	Today        func() core.Date
	LoadProgress func() (core.Progress, error)
	SaveProgress func(core.Progress) error
}

// DailyReviewModel is the Screen for a Daily Review: the Deck Run
// screen's controls over a core.DailyReview, writing Progress after every
// grade, self-graded or typed, so quitting mid-review loses nothing.
type DailyReviewModel struct {
	review        *core.DailyReview
	save          func(core.Progress) error
	saveErr       error
	parent        Screen // the menu to return to on esc; nil when launched directly
	showHelp      bool
	keysOffset    int
	pendingG      bool
	width, height int
}

// NewDailyReview returns a TUI model driving the given Daily Review.
func NewDailyReview(review *core.DailyReview, save func(core.Progress) error) DailyReviewModel {
	return DailyReviewModel{review: review, save: save}
}

// StartDailyReview loads the stored Progress and starts today's Daily Review
// over the whole deck, its cards answered per answer. It fails, starting
// nothing, when Progress cannot be read.
func StartDailyReview(deck core.Deck, dailyIO DailyReviewIO, ration int, answer core.Answer, src rand.Source) (DailyReviewModel, error) {
	progress, err := dailyIO.LoadProgress()
	if err != nil {
		return DailyReviewModel{}, err
	}
	review := core.NewDailyReview(deck, progress, dailyIO.Today(), ration, answer, src)
	return NewDailyReview(review, dailyIO.SaveProgress), nil
}

func (m DailyReviewModel) inTerminal(terminal core.Terminal) Screen {
	m.review.InTerminal(terminal)
	return m
}

func (m DailyReviewModel) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if m.showHelp {
			switch controlKey(msg) {
			case "ctrl+c":
				return m, tea.Quit
			case "?", "esc", "q", "space", "enter":
				m.showHelp = false
			}
			return m, nil
		}
		if m.review.Done() {
			return m.updateTodaysKeys(controlKey(msg))
		}
		if onTypingScreen(m.review) {
			return m.typeKey(msg)
		}
		switch controlKey(msg) {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			return m.leave()
		case "?":
			m.showHelp = true
		case "space", "enter":
			if onAnswerScreen(m.review) {
				m.review.Next()
			} else {
				m.review.Flip()
			}
		case "y":
			m.grade(true)
		case "n":
			m.grade(false)
		}
	}
	return m, nil
}

func (m *DailyReviewModel) grade(gotIt bool) {
	if !m.review.Grade(gotIt) {
		return
	}
	m.saveErr = m.save(m.review.Progress())
}

// typeKey handles a key press on the typing screen, writing Progress as soon
// as the Typed answer is got or missed.
func (m DailyReviewModel) typeKey(msg tea.KeyPressMsg) (Screen, tea.Cmd) {
	next, cmd := typingScreenKey(m, m.review, msg)
	if !onAnswerScreen(m.review) {
		return next, cmd
	}
	m.saveErr = m.save(m.review.Progress())
	return m, cmd
}

func (m DailyReviewModel) leave() (Screen, tea.Cmd) {
	if m.parent != nil {
		return backToMenu(m.parent)
	}
	return m, tea.Quit
}

func (m DailyReviewModel) View() string {
	var view string
	switch {
	case m.showHelp:
		view = m.helpOverlay()
	case m.review.Done():
		view = m.todaysKeysView()
	default:
		view = m.cardView()
	}
	if m.width == 0 || m.height == 0 {
		return view
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, view)
}

func (m DailyReviewModel) windowSize() (width, height int) { return m.width, m.height }

func (m DailyReviewModel) helpOverlay() string {
	if m.review.Done() {
		return helpView("Today's keys", m.todaysKeysBindings())
	}
	return helpView("Daily Review", withLeave(withTypedAnswers(m.review, deckRunBindings), m.parent != nil))
}

func (m DailyReviewModel) header() string {
	return titleStyle.Render("vimcards") + dimStyle.Render("  ·  Daily Review")
}

func (m DailyReviewModel) cardView() string {
	card, _ := m.review.Current()
	sep := faintStyle.Render("   ·   ")

	face := descriptionFace(card)
	hint := keyHint("space/enter", "flip") + sep
	if m.review.Flipped() {
		face = keysFace(card)
		hint = keyHint("y", "got it") + sep + keyHint("n", "missed it") + sep
	}
	hint += keyHint("?", "help") + sep + leaveHint(m.parent != nil)
	if typedFace, typedHint, typed := typedAnswerCard(m.review, card, menuWhen(m.parent != nil)); typed {
		face, hint = typedFace, typedHint
	}

	kind := faintStyle.Render("review")
	if m.review.CurrentIsNew() {
		kind = newCardBadge()
	}
	progress := dimStyle.Render(itoa(m.review.Remaining())+" remaining") + sep +
		requeuedBadge(m.review.Requeued()) + sep + kind

	lines := []string{m.header(), "", cardStyle.Render(face), "", progress, ""}
	if m.saveErr != nil {
		lines = append(lines, m.saveWarning(), "")
	}
	return lipgloss.JoinVertical(lipgloss.Center, append(lines, hint)...)
}

func newCardBadge() string {
	return lipgloss.NewStyle().Bold(true).Foreground(accent).Render("✦ new card")
}

func (m DailyReviewModel) saveWarning() string {
	return noticeStyle.Render("could not save progress: " + m.saveErr.Error())
}
