package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestAKeyPressBecomesCardNotation(t *testing.T) {
	presses := []struct {
		name  string
		press tea.KeyPressMsg
		want  string
	}{
		{"a", tea.KeyPressMsg{Code: 'a', Text: "a"}, "a"},
		{"shift+g", tea.KeyPressMsg{Code: 'g', Mod: tea.ModShift, ShiftedCode: 'G', Text: "G"}, "G"},
		{"shift+g with modifyOtherKeys", tea.KeyPressMsg{Code: 'G', Mod: tea.ModShift, Text: "G"}, "G"},
		{"?", tea.KeyPressMsg{Code: '?', Text: "?"}, "?"},
		{"<", tea.KeyPressMsg{Code: '<', Text: "<"}, "<"},
		{"{", tea.KeyPressMsg{Code: '{', Text: "{"}, "{"},
		{"space", tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}, "<Space>"},
		{"esc", tea.KeyPressMsg{Code: tea.KeyEscape}, "<Esc>"},
		{"esc with num lock on", tea.KeyPressMsg{Code: tea.KeyEscape, Mod: tea.ModNumLock}, "<Esc>"},
		{"ctrl+[", tea.KeyPressMsg{Code: '[', Mod: tea.ModCtrl}, "<C-[>"},
		{"enter", tea.KeyPressMsg{Code: tea.KeyEnter}, "<CR>"},
		{"ctrl+m", tea.KeyPressMsg{Code: 'm', Mod: tea.ModCtrl}, "<C-m>"},
		{"tab", tea.KeyPressMsg{Code: tea.KeyTab}, "<Tab>"},
		{"ctrl+i", tea.KeyPressMsg{Code: 'i', Mod: tea.ModCtrl}, "<C-i>"},
		{"backspace", tea.KeyPressMsg{Code: tea.KeyBackspace}, "<BS>"},
		{"ctrl+h", tea.KeyPressMsg{Code: 'h', Mod: tea.ModCtrl}, "<C-h>"},
		{"ctrl+w", tea.KeyPressMsg{Code: 'w', Mod: tea.ModCtrl}, "<C-w>"},
		{"ctrl+w with caps lock on", tea.KeyPressMsg{Code: 'w', Mod: tea.ModCtrl | tea.ModCapsLock}, "<C-w>"},
		{"ctrl+space", tea.KeyPressMsg{Code: tea.KeySpace, Mod: tea.ModCtrl}, "<C-Space>"},
		{"ctrl+/", tea.KeyPressMsg{Code: '/', Mod: tea.ModCtrl}, "<C-/>"},
		{"ctrl+^", tea.KeyPressMsg{Code: '^', Mod: tea.ModCtrl}, "<C-^>"},
		{"alt+a", tea.KeyPressMsg{Code: 'a', Mod: tea.ModAlt}, "<A-a>"},
		{"alt+shift+j", tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt | tea.ModShift, ShiftedCode: 'J'}, "<A-J>"},
		{"alt+shift+j under the kitty protocol", tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt | tea.ModShift}, "<A-J>"},
		{"ctrl+alt+x", tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl | tea.ModAlt}, "<C-A-x>"},
		{"ctrl+shift+x", tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl | tea.ModShift}, "<C-S-x>"},
		{"shift+tab", tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, "<S-Tab>"},
		{"shift+enter", tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift}, "<S-CR>"},
		{"ctrl+enter", tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModCtrl}, "<C-CR>"},
		{"super+s", tea.KeyPressMsg{Code: 's', Mod: tea.ModSuper}, "<D-s>"},
		{"up", tea.KeyPressMsg{Code: tea.KeyUp}, "<Up>"},
		{"down", tea.KeyPressMsg{Code: tea.KeyDown}, "<Down>"},
		{"left", tea.KeyPressMsg{Code: tea.KeyLeft}, "<Left>"},
		{"right", tea.KeyPressMsg{Code: tea.KeyRight}, "<Right>"},
		{"page up", tea.KeyPressMsg{Code: tea.KeyPgUp}, "<PageUp>"},
		{"page down", tea.KeyPressMsg{Code: tea.KeyPgDown}, "<PageDown>"},
		{"home", tea.KeyPressMsg{Code: tea.KeyHome}, "<Home>"},
		{"end", tea.KeyPressMsg{Code: tea.KeyEnd}, "<End>"},
		{"delete", tea.KeyPressMsg{Code: tea.KeyDelete}, "<Del>"},
		{"insert", tea.KeyPressMsg{Code: tea.KeyInsert}, "<Insert>"},
		{"f5", tea.KeyPressMsg{Code: tea.KeyF5}, "<F5>"},
		{"f12", tea.KeyPressMsg{Code: tea.KeyF12}, "<F12>"},
	}
	for _, tc := range presses {
		got, ok := keyNotation(tc.press)
		if !ok || got != tc.want {
			t.Errorf("%s is %q (a key: %v), want %q", tc.name, got, ok, tc.want)
		}
	}
}

func TestAShiftedSymbolHeldWithCtrlOrAltIsSpelledAsTheSymbolItTypes(t *testing.T) {
	const ctrlShift, altShift = tea.ModCtrl | tea.ModShift, tea.ModAlt | tea.ModShift
	presses := []struct {
		name  string
		press tea.KeyPressMsg
		want  string
	}{
		{"ctrl+shift+6 reported with the key it types", tea.KeyPressMsg{Code: '6', Mod: ctrlShift, ShiftedCode: '^'}, "<C-^>"},
		{"ctrl+shift+2 reported with the key it types", tea.KeyPressMsg{Code: '2', Mod: ctrlShift, ShiftedCode: '@'}, "<C-@>"},
		{"ctrl+shift+- reported with the key it types", tea.KeyPressMsg{Code: '-', Mod: ctrlShift, ShiftedCode: '_'}, "<C-_>"},
		{"ctrl+shift+ß on a German layout", tea.KeyPressMsg{Code: 'ß', Mod: ctrlShift, ShiftedCode: '?'}, "<C-?>"},
		{"alt+shift+1 reported with the key it types", tea.KeyPressMsg{Code: '1', Mod: altShift, ShiftedCode: '!'}, "<A-!>"},
		{"ctrl+shift+6 alone", tea.KeyPressMsg{Code: '6', Mod: ctrlShift}, "<C-^>"},
		{"ctrl+shift+2 alone", tea.KeyPressMsg{Code: '2', Mod: ctrlShift}, "<C-@>"},
		{"ctrl+shift+- alone", tea.KeyPressMsg{Code: '-', Mod: ctrlShift}, "<C-_>"},
		{"ctrl+shift+/ alone", tea.KeyPressMsg{Code: '/', Mod: ctrlShift}, "<C-?>"},
		{"alt+shift+1 alone", tea.KeyPressMsg{Code: '1', Mod: altShift}, "<A-!>"},
		{"ctrl+alt+shift+[ alone", tea.KeyPressMsg{Code: '[', Mod: ctrlShift | tea.ModAlt}, "<C-A-{>"},
		{"ctrl+6", tea.KeyPressMsg{Code: '6', Mod: tea.ModCtrl}, "<C-6>"},
		{"ctrl+shift+x reported with the key it types", tea.KeyPressMsg{Code: 'x', Mod: ctrlShift, ShiftedCode: 'X'}, "<C-S-x>"},
		{"ctrl+shift+ß with nothing to say what it types", tea.KeyPressMsg{Code: 'ß', Mod: ctrlShift}, "<C-S-ß>"},
	}
	for _, tc := range presses {
		got, ok := keyNotation(tc.press)
		if !ok || got != tc.want {
			t.Errorf("%s is %q (a key: %v), want %q", tc.name, got, ok, tc.want)
		}
	}
}

func TestAKeyCardNotationCannotWriteIsNoKey(t *testing.T) {
	for name, press := range map[string]tea.KeyPressMsg{
		"caps lock":  {Code: tea.KeyCapsLock},
		"left shift": {Code: tea.KeyLeftShift, Mod: tea.ModShift},
		"media play": {Code: tea.KeyMediaPlay},
	} {
		if got, ok := keyNotation(press); ok {
			t.Errorf("%s is %q, want it to be no key", name, got)
		}
	}
}
