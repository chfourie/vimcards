package tui

import "github.com/charmbracelet/lipgloss"

// binding is one row of the help overlay: a key (or key group) and the
// action it performs.
type binding struct {
	keys, action string
}

var deckRunBindings = []binding{
	{"space / enter", "flip the card"},
	{"y", "got it"},
	{"n", "missed it"},
	{"?", "toggle this help"},
	{"q / esc", "quit the run"},
}

var endlessBindings = []binding{
	{"space / enter", "flip, then next card"},
	{"?", "toggle this help"},
	{"q / esc", "quit"},
}

var referenceFlatBindings = []binding{
	{"j / k", "scroll down / up a line"},
	{"ctrl+d / ctrl+u", "scroll half a page"},
	{"} / {", "next / previous category"},
	{"g / G", "jump to top / bottom"},
	{"tab", "switch to two-pane layout"},
	{"?", "toggle this help"},
	{"q / esc", "leave the Reference"},
}

var referenceTwoPaneBindings = []binding{
	{"j / k", "select next / previous category"},
	{"ctrl+d / ctrl+u", "scroll cards half a page"},
	{"g / G", "select first / last category"},
	{"tab", "switch to flat layout"},
	{"?", "toggle this help"},
	{"q / esc", "leave the Reference"},
}

var setupBindings = []binding{
	{"j / k", "move up and down"},
	{"h / l", "choose an option, switch column"},
	{"g / G", "jump to top / bottom"},
	{"space", "select / toggle"},
	{"a", "all categories on or off"},
	{"enter", "start the drill"},
	{"?", "toggle this help"},
	{"q / esc", "quit"},
}

var helpBoxStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(faint).
	Padding(1, 4)

// helpView renders the `?` overlay: every control for the current screen,
// keys picked out against dim action text, in a rounded box matching the
// card styling.
func helpView(context string, bindings []binding) string {
	keyWidth := 0
	for _, b := range bindings {
		if w := lipgloss.Width(b.keys); w > keyWidth {
			keyWidth = w
		}
	}

	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(keysCol).Width(keyWidth)
	rows := make([]string, 0, len(bindings)+2)
	rows = append(rows, titleStyle.Render("help")+dimStyle.Render("  ·  "+context), "")
	for _, b := range bindings {
		rows = append(rows, keyStyle.Render(b.keys)+"   "+dimStyle.Render(b.action))
	}

	return lipgloss.JoinVertical(lipgloss.Center,
		helpBoxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, rows...)),
		"",
		faintStyle.Render("press ? or esc to close"),
	)
}
