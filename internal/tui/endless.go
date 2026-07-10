package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/chfourie/vimcards/internal/core"
)

// EndlessModel is the Bubble Tea model for an Endless Mode drill: it deals a
// random card forever with no grading and no progress, per the run beneath
// it. Like Model, it is a thin view over the core drill-session API (per
// ADR-0001).
type EndlessModel struct {
	run           *core.EndlessRun
	parent        tea.Model // the menu to return to on esc; nil when launched directly
	showHelp      bool
	width, height int
}

// NewEndless returns a TUI model driving the given Endless Mode run.
func NewEndless(run *core.EndlessRun) EndlessModel {
	return EndlessModel{run: run}
}

func (m EndlessModel) Init() tea.Cmd { return nil }

func (m EndlessModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
			if m.parent != nil {
				return m.parent, nil
			}
			return m, tea.Quit
		case "?":
			m.showHelp = true
		case " ", "enter":
			if m.run.Flipped() {
				m.run.Advance()
			} else {
				m.run.Flip()
			}
		}
	}
	return m, nil
}

func (m EndlessModel) View() string {
	var view string
	if m.showHelp {
		view = helpView("Endless Mode", withLeave(endlessBindings, m.parent != nil))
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

	return lipgloss.JoinVertical(lipgloss.Center,
		header,
		"",
		cardStyle.Render(face),
		"",
		hint,
	)
}
