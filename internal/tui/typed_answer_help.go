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

func withTypedAnswers(drill drill, base []binding) []binding {
	if !drill.TakesTypedAnswers() {
		return base
	}
	return append(append([]binding{}, typedAnswerBindings...), base...)
}
