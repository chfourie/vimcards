package tui

import (
	"math/rand/v2"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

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

// DailyReviewModel is the Bubble Tea model for a Daily Review: the Deck Run
// screen's controls over a core.DailyReview, writing Progress after every
// grade so quitting mid-review loses nothing.
type DailyReviewModel struct {
	review        *core.DailyReview
	save          func(core.Progress) error
	saveErr       error
	parent        tea.Model // the menu to return to on esc; nil when launched directly
	showHelp      bool
	width, height int
}

func NewDailyReview(review *core.DailyReview, save func(core.Progress) error) DailyReviewModel {
	return DailyReviewModel{review: review, save: save}
}

// StartDailyReview loads the stored Progress and starts today's Daily Review
// over the whole deck. It fails, starting nothing, when Progress cannot be
// read.
func StartDailyReview(deck core.Deck, dailyIO DailyReviewIO, ration int, src rand.Source) (DailyReviewModel, error) {
	progress, err := dailyIO.LoadProgress()
	if err != nil {
		return DailyReviewModel{}, err
	}
	review := core.NewDailyReview(deck, progress, dailyIO.Today(), ration, src)
	return NewDailyReview(review, dailyIO.SaveProgress), nil
}

func (m DailyReviewModel) Init() tea.Cmd { return nil }

func (m DailyReviewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		if m.showHelp {
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "?", "esc", "q", " ", "enter":
				m.showHelp = false
			}
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			return m.leave()
		case "?":
			m.showHelp = true
		case " ", "enter":
			if m.review.Done() {
				return m.leave()
			}
			m.review.Flip()
		case "y":
			m.grade(true)
		case "n":
			m.grade(false)
		}
	}
	return m, nil
}

func (m *DailyReviewModel) grade(gotIt bool) {
	if m.review.Done() || !m.review.Flipped() {
		return
	}
	m.review.Grade(gotIt)
	m.saveErr = m.save(m.review.Progress())
}

func (m DailyReviewModel) leave() (tea.Model, tea.Cmd) {
	if m.parent != nil {
		return backToMenu(m.parent)
	}
	return m, tea.Quit
}

func (m DailyReviewModel) View() string {
	var view string
	switch {
	case m.showHelp:
		view = helpView("Daily Review", withLeave(deckRunBindings, m.parent != nil))
	case m.review.Done():
		view = m.doneView()
	default:
		view = m.cardView()
	}
	if m.width == 0 || m.height == 0 {
		return view
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, view)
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

func (m DailyReviewModel) doneView() string {
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(goodCol).
		Padding(1, 4).
		Align(lipgloss.Center).
		Render(lipgloss.JoinVertical(lipgloss.Center,
			lipgloss.NewStyle().Bold(true).Foreground(goodCol).Render("✓ Done for today"),
			"",
			descStyle.Render("Nothing more is due. Come back tomorrow."),
		))

	lines := []string{m.header(), "", box, ""}
	if m.saveErr != nil {
		lines = append(lines, m.saveWarning(), "")
	}
	return lipgloss.JoinVertical(lipgloss.Center, append(lines, doneHint(m.parent != nil))...)
}
