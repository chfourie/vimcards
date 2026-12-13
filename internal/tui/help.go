package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// binding is one row of the help overlay: a key (or key group) and the
// action it performs.
type binding struct {
	keys, action string
}

// The drill/Reference binding sets omit the final "leave" row: it is appended
// per-model by leaveBindings, since backing out returns to the menu when the
// view was opened from it and quits when it was launched directly by a flag.

var deckRunBindings = []binding{
	{"space / enter", "flip the card"},
	{"y", "got it"},
	{"n", "missed it"},
	{"?", "toggle this help"},
}

var endlessBindings = []binding{
	{"space / enter", "flip, then next card"},
	{"?", "toggle this help"},
}

var referenceFlatBindings = []binding{
	{"j / k", "scroll down / up a line"},
	{"ctrl+d / ctrl+u", "scroll half a page"},
	{"} / {", "next / previous category"},
	{"gg / G", "jump to top / bottom"},
	{"/", "search; n / N for next / previous match"},
	{"tab", "switch to two-pane layout"},
	{"?", "toggle this help"},
}

var referenceTwoPaneBindings = []binding{
	{"j / k", "select next / previous category"},
	{"ctrl+d / ctrl+u", "scroll cards half a page"},
	{"gg / G", "select first / last category"},
	{"tab", "switch to flat layout"},
	{"?", "toggle this help"},
}

var setupBindings = []binding{
	{"j / k", "move up and down"},
	{"h / l", "choose an option, switch column"},
	{"gg / G", "jump to top / bottom"},
	{"space", "select / toggle"},
	{"a", "all categories on or off"},
	{"answer", "h / l: type the keys of a description-first card, or flip it"},
	{"new per batch", "h / l: the Daily Review's Ration, 5 to 50 New cards a pull"},
	{"enter", "start"},
	{"p", "manage Packs"},
	{"?", "toggle this help"},
	{"q / esc", "quit"},
}

// leaveBindings is the "how to back out" help row(s): esc returns to the menu
// and q quits outright when there is a menu to return to; otherwise the view
// was launched directly and both keys simply quit.
func leaveBindings(hasParent bool) []binding { return leaveBindingsTo(menuWhen(hasParent)) }

// leaveBindingsTo is leaveBindings for a view that backs out to the screen
// named backTo, or quits when backTo is empty.
func leaveBindingsTo(backTo string) []binding {
	if backTo != "" {
		return []binding{{"esc", "back to " + backTo}, {"q", "quit"}}
	}
	return []binding{{"q / esc", "quit"}}
}

func menuWhen(hasParent bool) string {
	if hasParent {
		return "the menu"
	}
	return ""
}

// withLeave returns base with the appropriate leave row(s) appended, without
// mutating base (which is a shared package-level slice).
func withLeave(base []binding, hasParent bool) []binding {
	return withLeaveTo(base, menuWhen(hasParent))
}

func withLeaveTo(base []binding, backTo string) []binding {
	out := append([]binding{}, base...)
	return append(out, leaveBindingsTo(backTo)...)
}

// leaveHint is the footer counterpart of leaveBindings.
func leaveHint(hasParent bool) string { return leaveHintTo(menuWhen(hasParent)) }

func leaveHintTo(backTo string) string {
	if backTo != "" {
		return keyHint("esc", shortName(backTo)) + faintStyle.Render("   ·   ") + keyHint("q", "quit")
	}
	return keyHint("q/esc", "quit")
}

// doneHint is the footer of a finished Deck Run or Daily Review: enter or esc
// return to the menu (q quits) when it was started from there, otherwise any
// of them simply exits.
func doneHint(hasParent bool) string { return doneHintTo(menuWhen(hasParent)) }

func doneHintTo(backTo string) string {
	if backTo != "" {
		return keyHint("enter/esc", shortName(backTo)) + faintStyle.Render("   ·   ") + keyHint("q", "quit")
	}
	return keyHint("q/esc/enter", "exit")
}

func shortName(screen string) string { return strings.TrimPrefix(screen, "the ") }

var helpBoxStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(faint).
	Padding(1, 4)

// helpKey handles a key press while a help overlay is up: ctrl+c quits, and
// each of the keys that closes the overlay closes it.
func helpKey(showHelp *bool, key string) tea.Cmd {
	switch key {
	case "ctrl+c":
		return tea.Quit
	case "?", "esc", "q", "space", "enter":
		*showHelp = false
	}
	return nil
}

// centred places view in the middle of a window of that size, or returns it
// as it is while the size is unknown.
func centred(view string, width, height int) string {
	if width == 0 || height == 0 {
		return view
	}
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, view)
}

// helpView renders the `?` overlay: every control for the current screen,
// keys picked out against dim action text, in a rounded box matching the
// card styling.
func helpView(context string, bindings []binding) string {
	rows := []string{titleStyle.Render("help") + dimStyle.Render("  ·  "+context), ""}
	rows = append(rows, bindingRows(bindings)...)

	return lipgloss.JoinVertical(lipgloss.Center,
		helpBoxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, rows...)),
		"",
		faintStyle.Render("press ? or esc to close"),
	)
}

// bindingRows renders one line per binding, the keys in a column as wide as
// the widest of them.
func bindingRows(bindings []binding) []string {
	keyWidth := 0
	for _, b := range bindings {
		if w := lipgloss.Width(b.keys); w > keyWidth {
			keyWidth = w
		}
	}

	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(keysCol).Width(keyWidth)
	rows := make([]string, 0, len(bindings))
	for _, b := range bindings {
		rows = append(rows, keyStyle.Render(b.keys)+"   "+dimStyle.Render(b.action))
	}
	return rows
}
