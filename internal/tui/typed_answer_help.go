package tui

// typedAnswerBindings is the part of a drill's help about Typed answers. It
// goes above the drill's own bindings, which then describe the cards that
// are flipped.
var typedAnswerBindings = []binding{
	{"type the keys", "answer a card that shows its description side:"},
	{"", "its keys or an Alternate is got it, a wrong key missed it"},
	{"<C-[> / <C-m>", "the same keys as <Esc> / <CR>: either answers a card"},
	{"space / enter", "next card, once the answer is shown"},
	{"ctrl+c", "pause while typing: resume, flip, leave, quit, help"},
	{"", ""},
	{"other cards", "are flipped:"},
}

// withTypedAnswers returns base, a drill's help bindings, under the help on
// Typed answers when drill takes them, and base alone when it takes none.
func withTypedAnswers(drill interface{ TakesTypedAnswers() bool }, base []binding) []binding {
	if !drill.TakesTypedAnswers() {
		return base
	}
	return append(append([]binding{}, typedAnswerBindings...), base...)
}
