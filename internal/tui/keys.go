package tui

import (
	tea "charm.land/bubbletea/v2"
)

// controlKey names a key press for vimcards' own controls. A terminal with
// the kitty keyboard protocol tells <C-[> from esc and <C-m> from enter; the
// controls take each pair as one key.
func controlKey(msg tea.KeyPressMsg) string {
	switch key := msg.String(); key {
	case "ctrl+[":
		return "esc"
	case "ctrl+m":
		return "enter"
	default:
		return key
	}
}
