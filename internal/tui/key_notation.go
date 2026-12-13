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

// usShiftedSymbols is what Shift types with each symbol key of a US
// keyboard: the layout assumed where the terminal does not say what a
// shifted key types.
var usShiftedSymbols = map[rune]rune{
	'`': '~', '1': '!', '2': '@', '3': '#', '4': '$', '5': '%', '6': '^',
	'7': '&', '8': '*', '9': '(', '0': ')', '-': '_', '=': '+',
	'[': '{', ']': '}', '\\': '|', ';': ':', '\'': '"', ',': '<', '.': '>', '/': '?',
}

// shiftedCharacter spells the character key of msg. Shift gives the
// character it types in place of an S modifier, <A-J> and <C-^>, not <A-S-j>
// and <C-S-6>; only a letter held with Ctrl keeps the S, since Ctrl takes no
// notice of a letter's case: <C-S-x>.
func shiftedCharacter(msg tea.KeyPressMsg, modifiers []string) (character string, remaining []string) {
	shifted := shiftedCode(msg)
	if shifted == 0 || msg.Mod.Contains(tea.ModCtrl) && unicode.IsLetter(shifted) {
		return string(msg.Code), modifiers
	}
	withoutShift := make([]string, 0, len(modifiers))
	for _, modifier := range modifiers {
		if modifier != "S" {
			withoutShift = append(withoutShift, modifier)
		}
	}
	return string(shifted), withoutShift
}

// shiftedCode is the character the key of msg types with Shift held, 0 when
// Shift is not held or nothing says what it types.
func shiftedCode(msg tea.KeyPressMsg) rune {
	switch {
	case !msg.Mod.Contains(tea.ModShift):
		return 0
	case msg.ShiftedCode != 0:
		return msg.ShiftedCode
	case unicode.IsLetter(msg.Code):
		return unicode.ToUpper(msg.Code)
	default:
		return usShiftedSymbols[msg.Code]
	}
}
