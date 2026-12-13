// Package tui is the terminal frontend for vimcards. It is a thin view over
// the core drill-session API (per ADR-0001): it renders the current card and
// translates keypresses into core calls, holding no drill logic of its own.
package tui

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/chfourie/vimcards/internal/core"
)

const (
	cardWidth       = 56
	cardBorderWidth = 2
)

// adaptiveColor is a colour that follows the terminal's background.
type adaptiveColor struct{ Light, Dark string }

var darkBackground = true

func (c adaptiveColor) RGBA() (r, g, b, a uint32) {
	if darkBackground {
		return lipgloss.Color(c.Dark).RGBA()
	}
	return lipgloss.Color(c.Light).RGBA()
}

var (
	accent  = adaptiveColor{Light: "#7C3AED", Dark: "#B794F6"}
	subtle  = adaptiveColor{Light: "#9A9A9A", Dark: "#5C5F77"}
	faint   = adaptiveColor{Light: "#B8B8B8", Dark: "#45475A"}
	text    = adaptiveColor{Light: "#2E2E2E", Dark: "#E6E6F0"}
	keysCol = adaptiveColor{Light: "#0F766E", Dark: "#94E2D5"}
	goodCol = adaptiveColor{Light: "#16A34A", Dark: "#A6E3A1"}
	warnCol = adaptiveColor{Light: "#CA8A04", Dark: "#F9E2AF"}

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(accent)
	dimStyle   = lipgloss.NewStyle().Foreground(subtle)
	faintStyle = lipgloss.NewStyle().Foreground(faint)

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(faint).
			Padding(1, 3).
			Width(cardWidth + cardBorderWidth).
			Align(lipgloss.Center)

	descStyle = lipgloss.NewStyle().Foreground(text)
	keysStyle = lipgloss.NewStyle().Bold(true).Foreground(keysCol)
	altStyle  = lipgloss.NewStyle().Foreground(subtle).Italic(true)

	keyHintStyle = lipgloss.NewStyle().Foreground(text)
)

var modeColors = map[core.Mode]adaptiveColor{
	core.ModeNormal:          {Light: "#2563EB", Dark: "#89B4FA"},
	core.ModeInsert:          {Light: "#16A34A", Dark: "#A6E3A1"},
	core.ModeVisual:          {Light: "#9333EA", Dark: "#CBA6F7"},
	core.ModeVisualLine:      {Light: "#9333EA", Dark: "#CBA6F7"},
	core.ModeVisualBlock:     {Light: "#9333EA", Dark: "#CBA6F7"},
	core.ModeCommand:         {Light: "#CA8A04", Dark: "#F9E2AF"},
	core.ModeOperatorPending: {Light: "#0891B2", Dark: "#89DCEB"},
	core.ModeTerminal:        {Light: "#DC2626", Dark: "#F38BA8"},
	core.ModeAny:             {Light: "#6B7280", Dark: "#9399B2"},
	core.ModeExplorer:        {Light: "#EA580C", Dark: "#FAB387"},
	core.ModePicker:          {Light: "#DB2777", Dark: "#F5C2E7"},
}

// Model is the Screen for a Deck Run, and for a practice round on
// Today's keys, which is a Deck Run under another name.
type Model struct {
	run           *core.DeckRun
	name          string
	parent        Screen // the screen to return to on esc; nil when launched directly
	parentName    string
	showHelp      bool
	width, height int
}

// New returns a TUI model driving the given Deck Run. The terminal hears the
// keys the user presses, so the run takes Typed answers.
func New(run *core.DeckRun) Model {
	run.TakeTypedAnswers()
	return Model{run: run, name: "Deck Run", parentName: "the menu"}
}

// newPractice returns a model driving a practice round on Today's keys that
// backs out to the Today's keys screen of review.
func newPractice(run *core.DeckRun, review DailyReviewModel) Model {
	return Model{
		run:        run,
		name:       "Practice · Today's keys",
		parent:     review,
		parentName: "Today's keys",
		width:      review.width,
		height:     review.height,
	}
}

func (m Model) backTo() string {
	if m.parent == nil {
		return ""
	}
	return m.parentName
}

func (m Model) Update(msg tea.Msg) (Screen, tea.Cmd) {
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
		if onTypingScreen(m.run) {
			return typingScreenKey(m, m.run, msg)
		}
		switch controlKey(msg) {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			return m.leave()
		case "?":
			m.showHelp = true
		case "space", "enter":
			switch {
			case m.run.Done():
				return m.leave()
			case onAnswerScreen(m.run):
				m.run.Next()
			case !m.run.Flipped():
				m.run.Flip()
			}
		case "y":
			m.run.Grade(true)
		case "n":
			m.run.Grade(false)
		}
	}
	return m, nil
}

// leave backs out of the run: to the screen it was started from, resized to
// the current window, otherwise quitting the program.
func (m Model) leave() (Screen, tea.Cmd) {
	if m.parent == nil {
		return m, tea.Quit
	}
	if m.width == 0 || m.height == 0 {
		return m.parent, nil
	}
	return m.parent.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
}

func (m Model) View() string {
	var view string
	switch {
	case m.showHelp:
		view = m.helpOverlay()
	case m.run.Done():
		view = m.endView()
	default:
		view = m.cardView()
	}
	if m.width == 0 || m.height == 0 {
		return view
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, view)
}

func (m Model) windowSize() (width, height int) { return m.width, m.height }

func (m Model) helpOverlay() string {
	return helpView(m.name, withLeaveTo(withTypedAnswers(m.run, deckRunBindings), m.backTo()))
}

func (m Model) header() string {
	return titleStyle.Render("vimcards") + dimStyle.Render("  ·  "+m.name)
}

func (m Model) cardView() string {
	card, _ := m.run.Current()
	pos, total := m.run.Progress()

	header := m.header()

	var face, sideLabel, hint string
	if m.run.VisibleSide() == core.SideKeys {
		face = keysFace(card)
		sideLabel = "keys side"
	} else {
		face = descriptionFace(card)
		sideLabel = "description side"
	}
	if m.run.Flipped() {
		hint = keyHint("y", "got it") + faintStyle.Render("   ·   ") +
			keyHint("n", "missed it") + faintStyle.Render("   ·   ") +
			keyHint("?", "help") + faintStyle.Render("   ·   ") +
			leaveHintTo(m.backTo())
	} else {
		hint = keyHint("space/enter", "flip") + faintStyle.Render("   ·   ") +
			keyHint("?", "help") + faintStyle.Render("   ·   ") +
			leaveHintTo(m.backTo())
	}
	if typedFace, typedHint, typed := typedAnswerCard(m.run, card, m.backTo()); typed {
		face, hint = typedFace, typedHint
	}

	progress := dimStyle.Render("card ") +
		lipgloss.NewStyle().Foreground(text).Bold(true).Render(itoa(pos)) +
		dimStyle.Render(" of "+itoa(total)) +
		faintStyle.Render("   ·   ") +
		dimStyle.Render(itoa(m.run.Remaining())+" remaining") +
		faintStyle.Render("   ·   ") +
		requeuedBadge(m.run.Requeued()) +
		faintStyle.Render("   ·   ") +
		faintStyle.Render(sideLabel)

	return lipgloss.JoinVertical(lipgloss.Center,
		header,
		"",
		cardStyle.Render(face),
		"",
		progress,
		"",
		hint,
	)
}

// descriptionFace renders the description side: the Vim mode and a
// description of the action/motion.
func descriptionFace(card core.Card) string {
	return lipgloss.JoinVertical(lipgloss.Center,
		modeBadge(card.Mode),
		"",
		descStyle.Render(card.Description),
	)
}

// keysFace renders the keys side: the canonical combination, with any
// alternates as secondary information.
func keysFace(card core.Card) string {
	lines := []string{
		modeBadge(card.Mode),
		"",
		keysStyle.Render(card.Keys),
	}
	if len(card.Alternates) > 0 {
		lines = append(lines, "",
			altStyle.Render("also  "+strings.Join(card.Alternates, "   ")))
	}
	return lipgloss.JoinVertical(lipgloss.Center, lines...)
}

func (m Model) endView() string {
	_, total := m.run.Progress()
	requeued := m.run.Requeued()

	summary := "You got all " + itoa(total) + " cards."
	if requeued > 0 {
		plural := "s"
		if requeued == 1 {
			plural = ""
		}
		summary = "You got all " + itoa(total) + " cards, with " + itoa(requeued) +
			" re-queue" + plural + " along the way."
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(goodCol).
		Padding(1, 4).
		Align(lipgloss.Center).
		Render(lipgloss.JoinVertical(lipgloss.Center,
			lipgloss.NewStyle().Bold(true).Foreground(goodCol).Render("✓ Run complete"),
			"",
			descStyle.Render(summary),
		))

	return lipgloss.JoinVertical(lipgloss.Center,
		m.header(),
		"",
		box,
		"",
		doneHintTo(m.backTo()),
	)
}

// requeuedBadge renders the running re-queue count, dimmed to grey at zero
// and picked out in amber once cards have come back for another try.
func requeuedBadge(n int) string {
	if n == 0 {
		return faintStyle.Render("0 re-queued")
	}
	return lipgloss.NewStyle().Foreground(warnCol).Render(itoa(n) + " re-queued")
}

func modeBadge(mode core.Mode) string {
	color, ok := modeColors[mode]
	if !ok {
		color = modeColors[core.ModeAny]
	}
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(color).
		Render("· " + strings.ToUpper(string(mode)) + " ·")
}

func keyHint(key, action string) string {
	return keyHintStyle.Render(key) + dimStyle.Render(" "+action)
}

func itoa(n int) string { return strconv.Itoa(n) }

// pressedGG tracks the gg chord (jump to top) across key presses: a leading
// g arms it, every other key disarms it, and a g while armed fires it.
func pressedGG(pendingG *bool, key string) (fired bool) {
	fired = *pendingG && key == "g"
	*pendingG = key == "g" && !fired
	return fired
}
