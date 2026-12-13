package tui

import (
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// controlKey names a key press for vimcards' own controls as a classic
// terminal reports it. A terminal with the kitty keyboard protocol tells
// apart chords that a classic one reports as one key, and the controls take
// each such group as that one key still: <C-[> as esc, <C-m> as enter,
// <C-i> as tab, and enter, esc, space, backspace or Ctrl with a letter
// whatever else is held that a classic terminal cannot report with it.
func controlKey(msg tea.KeyPressMsg) string {
	key := msg.Key()
	switch {
	case key.Code == tea.KeyEnter || key.Code == tea.KeyKpEnter:
		key.Mod &^= tea.ModShift | tea.ModCtrl
	case key.Code == tea.KeyEscape, key.Code == tea.KeySpace, key.Code == tea.KeyBackspace:
		key.Mod &^= tea.ModShift
	case key.Mod.Contains(tea.ModCtrl) && unicode.IsLetter(key.Code):
		key.Mod &^= tea.ModShift
	}

	switch name := key.String(); name {
	case "ctrl+[":
		return "esc"
	case "ctrl+m":
		return "enter"
	case "ctrl+i":
		return "tab"
	default:
		return name
	}
}
