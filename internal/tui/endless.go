package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/chfourie/vimcards/internal/core"
)

// EndlessModel is the Screen for an Endless Mode drill: it deals a
// random card forever with no grading and no progress, per the run beneath
// it. Like Model, it is a thin view over the core drill-session API (per
// ADR-0001).
type EndlessModel struct {
	run           *core.EndlessRun
	parent        Screen // the menu to return to on esc; nil when launched directly
	showHelp      bool
	width, height int
}

// NewEndless returns a TUI model driving the given Endless Mode run.
func NewEndless(run *core.EndlessRun) EndlessModel {
	return EndlessModel{run: run}
}

func (m EndlessModel) inTerminal(terminal core.Terminal) Screen {
	m.run.InTerminal(terminal)
	return m
}

func (m EndlessModel) Update(msg tea.Msg) (Screen, tea.Cmd) {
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
			if m.run.Flipped() || onAnswerScreen(m.run) {
				m.run.Advance()
			} else {
				m.run.Flip()
			}
		}
	}
	return m, nil
}

// leave backs out of the drill: to the menu it was started from, otherwise
// quitting the program.
func (m EndlessModel) leave() (Screen, tea.Cmd) {
	if m.parent != nil {
		return m.parent, nil
	}
	return m, tea.Quit
}

func (m EndlessModel) windowSize() (width, height int) { return m.width, m.height }

func (m EndlessModel) helpOverlay() string {
	return helpView("Endless Mode", withLeave(withTypedAnswers(m.run, endlessBindings), m.parent != nil))
}

func (m EndlessModel) View() string {
	var view string
	if m.showHelp {
		view = m.helpOverlay()
	} else {
		view = m.cardView()
	}
	if m.width == 0 || m.height == 0 {
		return view
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, view)
}

func (m EndlessModel) cardView() string {
	card := m.run.Current()

	header := titleStyle.Render("vimcards") + dimStyle.Render("  ·  Endless Mode")

	var face, hint string
	if m.run.VisibleSide() == core.SideKeys {
		face = keysFace(card)
	} else {
		face = descriptionFace(card)
	}
	if m.run.Flipped() {
		hint = keyHint("space/enter", "next card") + faintStyle.Render("   ·   ") +
			keyHint("?", "help") + faintStyle.Render("   ·   ") + leaveHint(m.parent != nil)
	} else {
		hint = keyHint("space/enter", "flip") + faintStyle.Render("   ·   ") +
			keyHint("?", "help") + faintStyle.Render("   ·   ") + leaveHint(m.parent != nil)
	}
	if typedFace, typedHint, typed := typedAnswerCard(m.run, card, menuWhen(m.parent != nil)); typed {
		face, hint = typedFace, typedHint
	}

	return lipgloss.JoinVertical(lipgloss.Center,
		header,
		"",
		cardStyle.Render(face),
		"",
		hint,
	)
}
