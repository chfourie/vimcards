package tui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

var notationKeyNames = map[rune]string{
	tea.KeyEscape: "Esc", tea.KeyEnter: "CR", tea.KeyTab: "Tab",
	tea.KeyBackspace: "BS", tea.KeySpace: "Space",
	tea.KeyDelete: "Del", tea.KeyInsert: "Insert",
	tea.KeyUp: "Up", tea.KeyDown: "Down", tea.KeyLeft: "Left", tea.KeyRight: "Right",
	tea.KeyHome: "Home", tea.KeyEnd: "End", tea.KeyPgUp: "PageUp", tea.KeyPgDown: "PageDown",
	tea.KeyF1: "F1", tea.KeyF2: "F2", tea.KeyF3: "F3", tea.KeyF4: "F4",
	tea.KeyF5: "F5", tea.KeyF6: "F6", tea.KeyF7: "F7", tea.KeyF8: "F8",
	tea.KeyF9: "F9", tea.KeyF10: "F10", tea.KeyF11: "F11", tea.KeyF12: "F12",
}

var notationModifiers = []struct {
	held   tea.KeyMod
	letter string
}{
	{tea.ModCtrl, "C"},
	{tea.ModAlt, "A"},
	{tea.ModShift, "S"},
	{tea.ModSuper, "D"},
}

// keyNotation spells a key press in card notation, the way a Pack writes a
// card's keys: G, <Space>, <C-w>, <S-Tab>. It is the one place a key event
// becomes card notation. It reports false for a key press card notation
// cannot write, such as a lock or media key.
func keyNotation(msg tea.KeyPressMsg) (notation string, ok bool) {
	if msg.Text != " " && utf8.RuneCountInString(msg.Text) == 1 {
		return msg.Text, true
	}

	var modifiers []string
	for _, modifier := range notationModifiers {
		if msg.Mod.Contains(modifier.held) {
			modifiers = append(modifiers, modifier.letter)
		}
	}

	name, named := notationKeyNames[msg.Code]
	if !named {
		if msg.Text != "" || msg.Code > unicode.MaxRune || !unicode.IsPrint(msg.Code) {
			return "", false
		}
		name, modifiers = shiftedCharacter(msg, modifiers)
		if len(modifiers) == 0 {
			return name, true
		}
	}
	return "<" + strings.Join(append(modifiers, name), "-") + ">", true
}

// shiftedCharacter spells the character key of msg. Without Ctrl, Shift
// gives the character it types, a capital for a letter, in place of an S
// modifier: <A-J>, not <A-S-j>.
func shiftedCharacter(msg tea.KeyPressMsg, modifiers []string) (character string, remaining []string) {
	withoutShift := make([]string, 0, len(modifiers))
	for _, modifier := range modifiers {
		if modifier != "S" {
			withoutShift = append(withoutShift, modifier)
		}
	}
	shiftOnly := msg.Mod.Contains(tea.ModShift) && !msg.Mod.Contains(tea.ModCtrl)
	switch {
	case shiftOnly && msg.ShiftedCode != 0:
		return string(msg.ShiftedCode), withoutShift
	case shiftOnly && unicode.IsLetter(msg.Code):
		return string(unicode.ToUpper(msg.Code)), withoutShift
	default:
		return string(msg.Code), modifiers
	}
}
