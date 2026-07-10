package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/chfourie/vimcards/internal/core"
)

// referenceKeysMax caps the width the keys column is padded to, so one very
// long combination doesn't push every description off to the right.
const referenceKeysMax = 24

var (
	catHeadStyle = lipgloss.NewStyle().Bold(true).Foreground(text).Underline(true)
	refModeStyle = lipgloss.NewStyle().Foreground(faint)
	sidebarSel   = lipgloss.NewStyle().Bold(true).Foreground(text)
	sidebarOff   = lipgloss.NewStyle().Foreground(subtle)
	sepStyle     = lipgloss.NewStyle().Foreground(faint)

	// matchStyle picks a search hit out of the surrounding line: dark text on
	// the amber used elsewhere for attention.
	matchStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#11111B")).Background(warnCol)
	promptStyle = lipgloss.NewStyle().Foreground(text)
)

// ReferenceModel is the Bubble Tea model for the Reference. It holds the
// scoped, category-grouped cards built by core and renders them in one of two
// Layouts, toggled in place with tab: flat (one scrolling column of category
// sections) or two-pane (a category sidebar beside the selected category's
// cards). Like the drill models it is a thin, strictly read-only view (per
// ADR-0001) — no flipping, grading, or shuffling — holding only view state
// (scroll offset, sidebar selection, and the pane's own scroll). Toggling the
// layout is reported through onLayout so the choice is persisted as the
// next session's default.
type ReferenceModel struct {
	sections []core.ReferenceCategory
	layout   core.Layout
	onLayout func(core.Layout)

	offset int // flat-layout scroll offset

	selCat     int // two-pane: selected sidebar category
	paneOffset int // two-pane: right-pane scroll, independent of selection

	pendingG bool      // a leading g is armed, waiting for the second g of gg
	parent   tea.Model // the menu to return to on esc; nil when launched directly

	// Flat-layout incremental search (vim-style /): while searching the query
	// is being typed and the view jumps to matches as it grows; once accepted
	// with enter the query and its highlight persist and n/N walk the matches.
	searching       bool
	query           string
	matchIdx        int // index into the current match list, for n/N
	preSearchOffset int // offset to restore if the search is cancelled

	showHelp      bool
	width, height int
}

// NewReference returns the Reference view over the given category-grouped
// sections (as built by core.Reference), opened in the given layout. onLayout,
// when non-nil, is called with the new layout each time the user toggles, so
// the last-used layout can be persisted; it may be nil (e.g. in tests).
func NewReference(sections []core.ReferenceCategory, layout core.Layout, onLayout func(core.Layout)) ReferenceModel {
	if layout == "" {
		layout = core.LayoutFlat
	}
	return ReferenceModel{sections: sections, layout: layout, onLayout: onLayout}
}

func (m ReferenceModel) Init() tea.Cmd { return nil }

func (m ReferenceModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		if m.showHelp {
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "?", "esc", "q", " ", "enter":
				m.showHelp = false
			}
			return m, nil
		}
		key := msg.String()
		// While typing a search query, keys feed the query rather than the
		// navigation bindings.
		if m.searching {
			if key == "ctrl+c" {
				return m, tea.Quit
			}
			m.updateSearch(key)
			return m, nil
		}
		// A leading g arms gg (jump to top); every other key disarms it.
		wasPendingG := m.pendingG
		m.pendingG = false
		switch key {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			if m.parent != nil {
				return m.parent, nil
			}
			return m, tea.Quit
		case "?":
			m.showHelp = true
			return m, nil
		case "tab":
			m.layout = m.layout.Toggle()
			if m.onLayout != nil {
				m.onLayout(m.layout)
			}
			return m, nil
		case "g":
			if wasPendingG {
				m.jumpTop()
			} else {
				m.pendingG = true
			}
			return m, nil
		case "/":
			// Search is a flat-layout affordance only.
			if m.layout != core.LayoutTwoPane {
				m.searching = true
				m.query = ""
				m.preSearchOffset = m.offset
			}
			return m, nil
		case "n":
			m.nextMatch(+1)
			return m, nil
		case "N":
			m.nextMatch(-1)
			return m, nil
		}
		if m.layout == core.LayoutTwoPane {
			m.updateTwoPane(key)
		} else {
			m.updateFlat(key)
		}
	}
	return m, nil
}

// updateFlat handles scrolling and category jumps for the flat layout.
func (m *ReferenceModel) updateFlat(key string) {
	lines, starts := m.flatLines(m.width)
	page := m.halfPage()
	switch key {
	case "j", "down":
		m.offset++
	case "k", "up":
		m.offset--
	case "ctrl+d":
		m.offset += page
	case "ctrl+u":
		m.offset -= page
	case "G":
		m.offset = len(lines)
	case "}":
		m.offset = nextCategory(starts, m.offset)
	case "{":
		m.offset = prevCategory(starts, m.offset)
	}
	m.offset = clampOffset(m.offset, len(lines), m.viewportHeight())
}

// updateTwoPane moves the sidebar selection (j/k, g/G) and scrolls the card
// pane (ctrl+d/u) independently; changing the selection resets the pane to
// its top so a new category is read from the start.
func (m *ReferenceModel) updateTwoPane(key string) {
	switch key {
	case "j", "down":
		if m.selCat < len(m.sections)-1 {
			m.selCat++
			m.paneOffset = 0
		}
	case "k", "up":
		if m.selCat > 0 {
			m.selCat--
			m.paneOffset = 0
		}
	case "G":
		if n := len(m.sections); n > 0 {
			m.selCat = n - 1
		}
		m.paneOffset = 0
	case "ctrl+d":
		m.paneOffset += m.halfPage()
	case "ctrl+u":
		m.paneOffset -= m.halfPage()
	}
	m.paneOffset = clampOffset(m.paneOffset, len(m.paneLines(m.paneWidth())), m.viewportHeight())
}

// jumpTop is the gg action: scroll the flat column to the first line, or in
// two-pane select the first category and reset its pane to the top.
func (m *ReferenceModel) jumpTop() {
	if m.layout == core.LayoutTwoPane {
		m.selCat, m.paneOffset = 0, 0
		return
	}
	m.offset = 0
}

// updateSearch handles a keypress while the search prompt is open: esc cancels
// (restoring the pre-search scroll), enter accepts (keeping the query and its
// highlight), backspace edits, and any single printable rune extends the query
// — each edit re-runs the incremental search.
func (m *ReferenceModel) updateSearch(key string) {
	switch key {
	case "esc":
		m.cancelSearch()
	case "enter":
		m.searching = false
	case "backspace":
		if m.query != "" {
			m.query = m.query[:len(m.query)-1]
			m.refreshSearch()
		}
	default:
		if r := []rune(key); len(r) == 1 {
			m.query += key
			m.refreshSearch()
		}
	}
}

func (m *ReferenceModel) cancelSearch() {
	m.searching = false
	m.query = ""
	m.offset = clampOffset(m.preSearchOffset, len(m.allFlatLines()), m.viewportHeight())
}

// refreshSearch re-runs the search after the query changes: it jumps to the
// first match at or after the current scroll position (wrapping to the first
// match overall), so typing walks the reader forward through the deck.
func (m *ReferenceModel) refreshSearch() {
	lines := m.searchMatchLines()
	if len(lines) == 0 {
		return
	}
	idx := 0
	for i, ln := range lines {
		if ln >= m.offset {
			idx = i
			break
		}
	}
	m.matchIdx = idx
	m.scrollToMatch(lines[idx])
}

// nextMatch moves to the next (dir +1) or previous (dir -1) match, wrapping at
// both ends. It is a no-op when there is no active query or no matches.
func (m *ReferenceModel) nextMatch(dir int) {
	lines := m.searchMatchLines()
	if len(lines) == 0 {
		return
	}
	m.matchIdx = (m.matchIdx + dir + len(lines)) % len(lines)
	m.scrollToMatch(lines[m.matchIdx])
}

// scrollToMatch scrolls the flat column so the given line sits at the top of
// the viewport (clamped so the final page stays full).
func (m *ReferenceModel) scrollToMatch(line int) {
	m.offset = clampOffset(line, len(m.allFlatLines()), m.viewportHeight())
}

// searchMatchLines returns, in order, the flat line index of every card whose
// keys, description, or alternates contain the query (case-insensitive); nil
// when the query is empty. The line accounting mirrors flatLines exactly: two
// lines per category header (title + blank), one per card, then a trailing
// blank.
func (m ReferenceModel) searchMatchLines() []int {
	if m.query == "" {
		return nil
	}
	q := strings.ToLower(m.query)
	var out []int
	line := 0
	for _, sec := range m.sections {
		line += 2
		for _, card := range sec.Cards {
			if cardMatches(card, q) {
				out = append(out, line)
			}
			line++
		}
		line++
	}
	return out
}

// allFlatLines is flatLines' line slice alone, for the several callers that
// only need the total line count for clamping.
func (m ReferenceModel) allFlatLines() []string {
	lines, _ := m.flatLines(m.width)
	return lines
}

// cardMatches reports whether the card's visible text contains the
// already-lowercased query.
func cardMatches(card core.Card, lowerQuery string) bool {
	if strings.Contains(strings.ToLower(card.Keys), lowerQuery) ||
		strings.Contains(strings.ToLower(card.Description), lowerQuery) {
		return true
	}
	for _, alt := range card.Alternates {
		if strings.Contains(strings.ToLower(alt), lowerQuery) {
			return true
		}
	}
	return false
}

// viewportHeight is the number of card lines visible at once, leaving room for
// the header, spacing, and the footer hint.
func (m ReferenceModel) viewportHeight() int {
	h := m.height - 4
	if h < 1 {
		h = 1
	}
	return h
}

func (m ReferenceModel) halfPage() int {
	if p := m.viewportHeight() / 2; p > 0 {
		return p
	}
	return 1
}

// keysWidth is the shared keys-column width: the widest keys string across all
// in-scope cards, capped so one long combination doesn't shove every
// description off to the right.
func (m ReferenceModel) keysWidth() int {
	keysW := 0
	for _, sec := range m.sections {
		for _, card := range sec.Cards {
			if w := lipgloss.Width(card.Keys); w > keysW {
				keysW = w
			}
		}
	}
	if keysW > referenceKeysMax {
		keysW = referenceKeysMax
	}
	return keysW
}

// flatLines renders the whole Reference as one column of styled lines and
// records the line index at which each category section starts (for the {/}
// category jumps).
func (m ReferenceModel) flatLines(width int) (lines []string, starts []int) {
	keysW := m.keysWidth()
	for _, sec := range m.sections {
		starts = append(starts, len(lines))
		lines = append(lines,
			catHeadStyle.Render(sec.Category)+dimStyle.Render("  ·  "+itoa(len(sec.Cards))+" cards"),
			"")
		for _, card := range sec.Cards {
			lines = append(lines, "  "+referenceCardLine(card, keysW, width-2, m.query))
		}
		lines = append(lines, "")
	}
	return lines, starts
}

// referenceCardLine renders one card line per the validated rule: canonical
// keys, then description; a mode badge only when the mode is not normal/any;
// alternates always appended as secondary "(also …)" text.
// query, when non-empty, highlights its matches within the keys, description,
// and alternates (case-insensitive).
func referenceCardLine(card core.Card, keysW, width int, query string) string {
	line := padRight(highlight(card.Keys, query, keysStyle), keysW+2) +
		highlight(card.Description, query, descStyle)
	if card.Mode != core.ModeNormal && card.Mode != core.ModeAny {
		line += refModeStyle.Render("  [" + string(card.Mode) + "]")
	}
	if len(card.Alternates) > 0 {
		line += highlight("  (also "+strings.Join(card.Alternates, ", ")+")", query, altStyle)
	}
	if width > 0 && lipgloss.Width(line) > width {
		return lipgloss.NewStyle().MaxWidth(width).Render(line)
	}
	return line
}

// highlight renders text in base, with each case-insensitive occurrence of
// query picked out in matchStyle. With an empty query it is just base.Render.
func highlight(text, query string, base lipgloss.Style) string {
	if query == "" {
		return base.Render(text)
	}
	lower, q := strings.ToLower(text), strings.ToLower(query)
	var b strings.Builder
	for {
		i := strings.Index(lower, q)
		if i < 0 {
			b.WriteString(base.Render(text))
			return b.String()
		}
		b.WriteString(base.Render(text[:i]))
		b.WriteString(matchStyle.Render(text[i : i+len(q)]))
		text, lower = text[i+len(q):], lower[i+len(q):]
	}
}

// sidebarWidth is the width of the two-pane category sidebar: the widest
// category name plus room for the selection marker and card count.
func (m ReferenceModel) sidebarWidth() int {
	w := 0
	for _, sec := range m.sections {
		if lw := lipgloss.Width(sec.Category); lw > w {
			w = lw
		}
	}
	return w + 8
}

// paneWidth is the width available to the two-pane card pane, to the right of
// the sidebar and separator.
func (m ReferenceModel) paneWidth() int {
	w := m.width - m.sidebarWidth() - 4
	if w < 1 {
		w = 1
	}
	return w
}

// paneLines renders the selected category's cards for the two-pane right pane,
// using the shared card-line rule.
func (m ReferenceModel) paneLines(width int) []string {
	if len(m.sections) == 0 {
		return nil
	}
	sec := m.sections[m.selCat]
	keysW := m.keysWidth()
	lines := []string{
		catHeadStyle.Render(sec.Category) + dimStyle.Render("  ·  "+itoa(len(sec.Cards))+" cards"),
		"",
	}
	for _, card := range sec.Cards {
		lines = append(lines, referenceCardLine(card, keysW, width, ""))
	}
	return lines
}

func (m ReferenceModel) View() string {
	if m.showHelp {
		view := helpView("Reference", m.bindings())
		if m.width == 0 || m.height == 0 {
			return view
		}
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, view)
	}
	if m.width == 0 || m.height == 0 {
		return "loading…"
	}
	if m.layout == core.LayoutTwoPane {
		return m.twoPaneView()
	}
	return m.flatView()
}

func (m ReferenceModel) flatView() string {
	header := titleStyle.Render("vimcards") + dimStyle.Render("  ·  Reference")

	var hint string
	switch {
	case m.searching || m.query != "":
		hint = m.searchHint()
	default:
		hint = keyHint("j/k", "scroll") + faintStyle.Render("   ·   ") +
			keyHint("ctrl+d/u", "page") + faintStyle.Render("   ·   ") +
			keyHint("{/}", "category") + faintStyle.Render("   ·   ") +
			keyHint("gg/G", "top/bottom") + faintStyle.Render("   ·   ") +
			keyHint("/", "search") + faintStyle.Render("   ·   ") +
			keyHint("tab", "two-pane") + faintStyle.Render("   ·   ") +
			keyHint("?", "help") + faintStyle.Render("   ·   ") +
			leaveHint(m.parent != nil)
	}

	lines, _ := m.flatLines(m.width)
	body := window(lines, m.offset, m.viewportHeight())
	return header + "\n\n" + body + "\n" + hint
}

// searchHint is the footer while a search is open or accepted: the typed query
// with a live match count, then the relevant keys. A caret marks the prompt
// while still typing; once accepted, n/N walk the matches.
func (m ReferenceModel) searchHint() string {
	n := len(m.searchMatchLines())
	var count string
	switch {
	case m.query == "":
		count = ""
	case n == 0:
		count = faintStyle.Render("  no matches")
	default:
		of := "matches"
		if n == 1 {
			of = "match"
		}
		count = faintStyle.Render("  " + itoa(m.matchIdx+1) + "/" + itoa(n) + " " + of)
	}
	if m.searching {
		return promptStyle.Render("/"+m.query) + cursorStyle.Render("▏") + count +
			faintStyle.Render("   ·   ") + keyHint("enter", "accept") +
			faintStyle.Render("   ·   ") + keyHint("esc", "cancel")
	}
	return promptStyle.Render("/"+m.query) + count +
		faintStyle.Render("   ·   ") + keyHint("n/N", "next/prev") +
		faintStyle.Render("   ·   ") + keyHint("/", "search") +
		faintStyle.Render("   ·   ") + leaveHint(m.parent != nil)
}

func (m ReferenceModel) twoPaneView() string {
	header := titleStyle.Render("vimcards") + dimStyle.Render("  ·  Reference")
	hint := keyHint("j/k", "category") + faintStyle.Render("   ·   ") +
		keyHint("ctrl+d/u", "scroll cards") + faintStyle.Render("   ·   ") +
		keyHint("gg/G", "first/last") + faintStyle.Render("   ·   ") +
		keyHint("tab", "flat") + faintStyle.Render("   ·   ") +
		keyHint("?", "help") + faintStyle.Render("   ·   ") +
		leaveHint(m.parent != nil)

	sideW := m.sidebarWidth()
	side := make([]string, 0, len(m.sections))
	for i, sec := range m.sections {
		marker, sty := "  ", sidebarOff
		if i == m.selCat {
			marker, sty = cursorStyle.Render("❯ "), sidebarSel
		}
		name := padRight(sec.Category, sideW-6)
		side = append(side, marker+sty.Render(name)+faintStyle.Render(itoa(len(sec.Cards))))
	}

	h := m.viewportHeight()
	paneW := m.paneWidth()
	left := lipgloss.NewStyle().Width(sideW).Height(h).MaxHeight(h).Render(strings.Join(side, "\n"))
	sep := sepStyle.Height(h).Render(strings.TrimRight(strings.Repeat("│\n", h), "\n"))
	right := lipgloss.NewStyle().Width(paneW).Height(h).MaxHeight(h).
		Render(window(m.paneLines(paneW), m.paneOffset, h))

	body := lipgloss.JoinHorizontal(lipgloss.Top, left, " ", sep, " ", right)
	return header + "\n\n" + body + "\n" + hint
}

// bindings is the `?` help set for the current layout: the two layouts share
// most keys but j/k differ (line scroll vs category selection), and the toggle
// names where it will switch to.
func (m ReferenceModel) bindings() []binding {
	base := referenceFlatBindings
	if m.layout == core.LayoutTwoPane {
		base = referenceTwoPaneBindings
	}
	return withLeave(base, m.parent != nil)
}

// window returns the slice of lines visible at offset for a viewport of the
// given height, joined into a block.
func window(lines []string, offset, height int) string {
	if offset < 0 {
		offset = 0
	}
	end := offset + height
	if end > len(lines) {
		end = len(lines)
	}
	if offset > len(lines) {
		offset = len(lines)
	}
	return strings.Join(lines[offset:end], "\n")
}

// clampOffset keeps offset within [0, max] where max leaves the final page
// full (so scrolling to the bottom never shows a page of blank lines).
func clampOffset(offset, total, height int) int {
	max := total - height
	if max < 0 {
		max = 0
	}
	if offset > max {
		offset = max
	}
	if offset < 0 {
		offset = 0
	}
	return offset
}

// nextCategory returns the start line of the first category below offset, or
// offset unchanged when already at or past the last category.
func nextCategory(starts []int, offset int) int {
	for _, s := range starts {
		if s > offset {
			return s
		}
	}
	return offset
}

// prevCategory returns the start line of the category above offset, or 0 when
// already at or above the first.
func prevCategory(starts []int, offset int) int {
	prev := 0
	for _, s := range starts {
		if s < offset {
			prev = s
		}
	}
	return prev
}

// padRight right-pads s with spaces to width w (no-op when already wider).
func padRight(s string, w int) string {
	if gap := w - lipgloss.Width(s); gap > 0 {
		return s + strings.Repeat(" ", gap)
	}
	return s
}
