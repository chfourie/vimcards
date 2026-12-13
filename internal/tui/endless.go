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
	drillScreen
	run    *core.EndlessRun
	parent Screen // the menu to return to on esc; nil when launched directly
}

// NewEndless returns a TUI model driving the given Endless Mode run.
func NewEndless(run *core.EndlessRun) EndlessModel {
	return EndlessModel{drillScreen: drillScreen{drill: run}, run: run}
}

func (m EndlessModel) Update(msg tea.Msg) (Screen, tea.Cmd) {
	return follow(m, m.control(msg))
}

// leave backs out of the drill: to the menu it was started from, otherwise
// quitting the program.
func (m EndlessModel) leave() (Screen, tea.Cmd) {
	if m.parent != nil {
		return m.parent, nil
	}
	return m, tea.Quit
}

func (m EndlessModel) helpOverlay() string {
	return m.help("Endless Mode", endlessBindings, menuWhen(m.parent != nil))
}

func (m EndlessModel) View() string {
	if m.showHelp {
		return m.centred(m.helpOverlay())
	}
	return m.centred(m.cardView())
}

func (m EndlessModel) cardView() string {
	face, hint := m.cardFace(m.run.Current(), menuWhen(m.parent != nil))

	return lipgloss.JoinVertical(lipgloss.Center,
		titleStyle.Render("vimcards")+dimStyle.Render("  ·  Endless Mode"),
		"",
		cardStyle.Render(face),
		"",
		hint,
	)
}
