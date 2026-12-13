package core

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// key is one key press in card notation, spelled one way however a Pack or a
// frontend wrote it: a plain character such as d or G, or a special key in
// angle brackets such as <C-w>, <Esc> or <S-Tab>, its modifiers in the order
// C, A, S, D.
type key string

const spaceKey key = "<Space>"

// sameKeys names the keys that count as another key: Vim cannot tell the two
// apart, though a terminal with the kitty keyboard protocol can.
var sameKeys = map[key]key{
	"<C-[>": "<Esc>",
	"<C-m>": "<CR>",
}

// keyNames spells the keys card notation writes by name, by that name in
// lower case.
var keyNames = map[string]string{
	"esc": "Esc", "cr": "CR", "enter": "CR", "return": "CR",
	"tab": "Tab", "bs": "BS", "space": "Space", "leader": "Space",
	"del": "Del", "insert": "Insert",
	"up": "Up", "down": "Down", "left": "Left", "right": "Right",
	"home": "Home", "end": "End", "pageup": "PageUp", "pagedown": "PageDown",
	"f1": "F1", "f2": "F2", "f3": "F3", "f4": "F4", "f5": "F5", "f6": "F6",
	"f7": "F7", "f8": "F8", "f9": "F9", "f10": "F10", "f11": "F11", "f12": "F12",
}

// characterNames holds the names card notation gives characters it cannot
// always write plainly.
var characterNames = map[string]string{"lt": "<", "bar": "|", "bslash": `\`}

// modifierOrder lists the modifier letters in the order a key spells them.
// Vim reads M as A.
const modifierOrder = "CASD"

// step is one thing a combination asks the user to type: a key, or a
// placeholder that any one fitting key answers, or one or more of them where
// it repeats.
type step struct {
	key     key
	fits    func(key) bool
	repeats bool
}

func (s step) takes(pressed key) bool {
	if s.fits != nil {
		return s.fits(pressed)
	}
	return s.key == pressed
}

// placeholders holds the placeholders a Typed answer fills in, by the name
// card notation writes in braces. Any other name in braces is open-ended.
var placeholders = map[string]step{
	"char":  {fits: typesACharacter},
	"count": {fits: typesOneFrom('0', '9'), repeats: true},
	"reg":   {fits: typesALetterDigitOr(registerPunctuation)},
	"mark":  {fits: typesALetterDigitOr(markPunctuation)},
	"a-z":   {fits: typesOneFrom('a', 'z')},
	"A-Z":   {fits: typesOneFrom('A', 'Z')},
}

// Vim names a register or a mark with an ASCII letter, a digit or one of
// these.
const (
	registerPunctuation = `"-_*+/:.%#=~`
	markPunctuation     = "`'\"[]<>^.(){}"
)

// typesACharacter reports whether pressed is a key that types one
// character, Space included, and not a special key such as <Esc> or <C-w>.
func typesACharacter(pressed key) bool {
	_, ok := characterTyped(pressed)
	return ok
}

func typesOneFrom(first, last rune) func(key) bool {
	return func(pressed key) bool {
		character, ok := characterTyped(pressed)
		return ok && first <= character && character <= last
	}
}

func typesALetterDigitOr(punctuation string) func(key) bool {
	return func(pressed key) bool {
		character, ok := characterTyped(pressed)
		switch {
		case !ok:
			return false
		case 'a' <= character && character <= 'z', 'A' <= character && character <= 'Z', '0' <= character && character <= '9':
			return true
		default:
			return strings.ContainsRune(punctuation, character)
		}
	}
}

func characterTyped(pressed key) (character rune, ok bool) {
	if pressed == spaceKey {
		return ' ', true
	}
	character, size := utf8.DecodeRuneInString(string(pressed))
	return character, size > 0 && size == len(pressed)
}

// readCombination reads a key combination in card notation as the steps to
// type, in order. The steps end before the combination's first open-ended
// placeholder, such as the {motion} of d{motion}: what the user would type
// from there on is theirs to choose, so the keys before it are the whole
// answer. It reports false for a combination it cannot read that way: one
// naming a key vimcards does not know, such as <Plug>, or one with nothing
// to type before its open-ended part.
func readCombination(notation string) (steps []step, ok bool) {
	for rest := notation; rest != ""; {
		if name, length := readPlaceholder(rest); length > 0 {
			placeholder, typedInFull := placeholders[name]
			if !typedInFull {
				break
			}
			steps = append(steps, placeholder)
			rest = rest[length:]
			continue
		}
		next, length, ok := readNextKey(rest)
		if !ok {
			return nil, false
		}
		steps = append(steps, step{key: next})
		rest = rest[length:]
	}
	return steps, len(steps) > 0
}

// readPlaceholder reads the placeholder notation starts with: a name in
// braces, such as {char} or {a-z}, and not the key { itself. It reports the
// name and how many bytes of notation spell the placeholder, 0 when notation
// starts with something else.
func readPlaceholder(notation string) (name string, length int) {
	closing := strings.IndexByte(notation, '}')
	if notation[0] != '{' || closing < 2 {
		return "", 0
	}
	name = notation[1:closing]
	for _, char := range name {
		if char != '-' && !unicode.IsLetter(char) {
			return "", 0
		}
	}
	return name, closing + 1
}

// readKey reads typed, one key press in card notation. Anything else is a
// key that answers no card.
func readKey(typed string) key {
	if typed == "" {
		return ""
	}
	if next, length, ok := readNextKey(typed); ok && length == len(typed) {
		return next
	}
	return key(typed)
}

// readNextKey reads the key that notation, which is not empty, starts with
// and reports how many bytes of notation spell it. It reports false when
// notation starts with a special key it does not know.
func readNextKey(notation string) (next key, length int, ok bool) {
	if notation[0] == ' ' {
		return spaceKey, 1, true
	}
	if closing := closingBracket(notation); closing > 0 {
		special, known := readSpecialKey(notation[1:closing])
		if known {
			return special, closing + 1, true
		}
		if isKeyName(notation[1:closing]) {
			return "", 0, false
		}
	}
	_, size := utf8.DecodeRuneInString(notation)
	return key(notation[:size]), size, true
}

// closingBracket finds the > that closes the < notation starts with, the
// second of two where the key between the brackets is > itself. It returns 0
// when notation does not start with a bracketed key.
func closingBracket(notation string) int {
	closing := strings.IndexByte(notation, '>')
	if notation[0] != '<' || closing < 0 {
		return 0
	}
	if strings.HasSuffix(notation[:closing], "-") && strings.HasPrefix(notation[closing+1:], ">") {
		return closing + 1
	}
	return closing
}

// isKeyName reports whether name reads as the name of a key, such as Plug or
// S-F13, as opposed to characters that happen to sit between a < key and a >
// key.
func isKeyName(name string) bool {
	if utf8.RuneCountInString(name) < 2 {
		return false
	}
	for _, char := range name {
		if char != '-' && !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			return false
		}
	}
	return true
}

// readSpecialKey reads what card notation writes between angle brackets:
// modifiers, each followed by a dash, then a key name or a single character.
func readSpecialKey(bracketed string) (special key, known bool) {
	modifiers, name := splitModifiers(bracketed)
	lower := strings.ToLower(name)
	switch {
	case characterNames[lower] != "":
		name = characterNames[lower]
	case keyNames[lower] != "":
		name = keyNames[lower]
	case utf8.RuneCountInString(name) != 1 || modifiers == "":
		return "", false
	}

	if utf8.RuneCountInString(name) == 1 {
		modifiers, name = foldCase(modifiers, name)
		if modifiers == "" {
			return key(name), true
		}
	}
	special = key("<" + dashed(modifiers) + name + ">")
	if same, ok := sameKeys[special]; ok {
		return same, true
	}
	return special, true
}

// foldCase spells a modified character the one way Vim reads it: Ctrl takes
// no notice of a letter's case, and Shift with a letter is its capital.
func foldCase(modifiers, character string) (foldedModifiers, folded string) {
	letter, _ := utf8.DecodeRuneInString(character)
	switch {
	case strings.Contains(modifiers, "C"):
		return modifiers, strings.ToLower(character)
	case strings.Contains(modifiers, "S") && unicode.IsLetter(letter):
		return strings.Replace(modifiers, "S", "", 1), strings.ToUpper(character)
	default:
		return modifiers, character
	}
}

// splitModifiers separates the modifiers leading bracketed, returned as
// their letters in modifierOrder, from the key they modify.
func splitModifiers(bracketed string) (modifiers, name string) {
	held := map[byte]bool{}
	name = bracketed
	for len(name) > 2 && name[1] == '-' {
		modifier := name[0] &^ 0x20
		if modifier == 'M' {
			modifier = 'A'
		}
		if strings.IndexByte(modifierOrder, modifier) < 0 {
			break
		}
		held[modifier] = true
		name = name[2:]
	}
	for i := range len(modifierOrder) {
		if held[modifierOrder[i]] {
			modifiers += modifierOrder[i : i+1]
		}
	}
	return modifiers, name
}

func dashed(modifiers string) string {
	var out strings.Builder
	for _, modifier := range modifiers {
		out.WriteRune(modifier)
		out.WriteByte('-')
	}
	return out.String()
}
