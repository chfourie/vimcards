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
)

// ReferenceModel is the Bubble Tea model for the Reference's flat layout: one
// scrolling column of category sections over the scoped, category-grouped
// cards built by core. Like the drill models it is a thin, strictly read-only
// view (per ADR-0001) — no flipping, grading, or shuffling — holding only the
// scroll offset.
type ReferenceModel struct {
	sections      []core.ReferenceCategory
	offset        int
	showHelp      bool
	width, height int
}

// NewReference returns the flat-layout Reference view over the given
// category-grouped sections (as built by core.Reference).
func NewReference(sections []core.ReferenceCategory) ReferenceModel {
	return ReferenceModel{sections: sections}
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
		lines, starts := m.flatLines(m.width)
		page := m.halfPage()
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "?":
			m.showHelp = true
		case "j", "down":
			m.offset++
		case "k", "up":
			m.offset--
		case "ctrl+d":
			m.offset += page
		case "ctrl+u":
			m.offset -= page
		case "g":
			m.offset = 0
		case "G":
			m.offset = len(lines)
		case "}":
			m.offset = nextCategory(starts, m.offset)
		case "{":
			m.offset = prevCategory(starts, m.offset)
		}
		m.offset = clampOffset(m.offset, len(lines), m.viewportHeight())
	}
	return m, nil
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

// flatLines renders the whole Reference as one column of styled lines and
// records the line index at which each category section starts (for the {/}
// category jumps).
func (m ReferenceModel) flatLines(width int) (lines []string, starts []int) {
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

	for _, sec := range m.sections {
		starts = append(starts, len(lines))
		lines = append(lines,
			catHeadStyle.Render(sec.Category)+dimStyle.Render("  ·  "+itoa(len(sec.Cards))+" cards"),
			"")
		for _, card := range sec.Cards {
			lines = append(lines, referenceCardLine(card, keysW, width))
		}
		lines = append(lines, "")
	}
	return lines, starts
}

// referenceCardLine renders one card line per the validated rule: canonical
// keys, then description; a mode badge only when the mode is not normal/any;
// alternates always appended as secondary "(also …)" text.
func referenceCardLine(card core.Card, keysW, width int) string {
	line := "  " + keysStyle.Render(padRight(card.Keys, keysW+2)) + descStyle.Render(card.Description)
	if card.Mode != core.ModeNormal && card.Mode != core.ModeAny {
		line += refModeStyle.Render("  [" + string(card.Mode) + "]")
	}
	if len(card.Alternates) > 0 {
		line += altStyle.Render("  (also " + strings.Join(card.Alternates, ", ") + ")")
	}
	if width > 0 && lipgloss.Width(line) > width {
		return lipgloss.NewStyle().MaxWidth(width).Render(line)
	}
	return line
}

func (m ReferenceModel) View() string {
	if m.showHelp {
		view := helpView("Reference", referenceBindings)
		if m.width == 0 || m.height == 0 {
			return view
		}
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, view)
	}
	if m.width == 0 || m.height == 0 {
		return "loading…"
	}

	header := titleStyle.Render("vimcards") + dimStyle.Render("  ·  Reference")
	hint := keyHint("j/k", "scroll") + faintStyle.Render("   ·   ") +
		keyHint("ctrl+d/u", "page") + faintStyle.Render("   ·   ") +
		keyHint("{/}", "category") + faintStyle.Render("   ·   ") +
		keyHint("g/G", "top/bottom") + faintStyle.Render("   ·   ") +
		keyHint("?", "help") + faintStyle.Render("   ·   ") +
		keyHint("q", "quit")

	lines, _ := m.flatLines(m.width)
	body := window(lines, m.offset, m.viewportHeight())
	return header + "\n\n" + body + "\n" + hint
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
