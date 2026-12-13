package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/chfourie/vimcards/internal/core"
)

var specialKeys = map[string]rune{
	"esc":       tea.KeyEscape,
	"enter":     tea.KeyEnter,
	"backspace": tea.KeyBackspace,
	"tab":       tea.KeyTab,
	"left":      tea.KeyLeft,
	"right":     tea.KeyRight,
}

// key is the key press Bubble Tea reports for s: a named special key, a ctrl
// chord, or a printable character. A ctrl chord that shares a byte with a
// special key in a classic terminal, such as ctrl+[ with esc, arrives as the
// chord only under the kitty keyboard protocol.
func key(s string) tea.KeyPressMsg {
	if code, ok := specialKeys[s]; ok {
		return tea.KeyPressMsg{Code: code}
	}
	if letter, ok := strings.CutPrefix(s, "ctrl+"); ok {
		return tea.KeyPressMsg{Code: []rune(letter)[0], Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(s)[0], Text: s}
}

func sampleRef(parent Screen) ReferenceModel {
	secs := []core.ReferenceCategory{
		{Category: "windows/panes", Cards: core.Deck{
			{Mode: core.ModeNormal, Description: "split window horizontally", Keys: "<C-w>s"},
			{Mode: core.ModeNormal, Description: "split window vertically", Keys: "<C-w>v"},
		}},
		{Category: "editing", Cards: core.Deck{
			{Mode: core.ModeNormal, Description: "delete a line", Keys: "dd"},
			{Mode: core.ModeNormal, Description: "join lines", Keys: "J"},
		}},
	}
	m := NewReference(secs, core.LayoutFlat, nil)
	m.parent = parent
	// A short viewport (height-4 = 2 visible rows) so scrolling is meaningful;
	// the sample deck is 10 flat lines.
	m.width, m.height = 80, 6
	return m
}

func send(m Screen, keys ...string) Screen {
	for _, k := range keys {
		m, _ = m.Update(key(k))
	}
	return m
}

func TestEscReturnsToParent(t *testing.T) {
	parent := sampleRef(nil) // stand-in menu
	m := sampleRef(parent)
	got, _ := m.Update(key("esc"))
	if _, ok := got.(ReferenceModel); !ok {
		t.Fatalf("esc did not return a model")
	}
	// The returned model must be the parent instance (has parent==nil).
	if got.(ReferenceModel).parent != nil {
		t.Fatalf("esc did not return the parent model")
	}
}

func TestEscQuitsWhenNoParent(t *testing.T) {
	m := sampleRef(nil)
	_, cmd := m.Update(key("esc"))
	if cmd == nil {
		t.Fatalf("esc with no parent should quit (non-nil cmd)")
	}
}

func TestGGJumpsTop(t *testing.T) {
	m := sampleRef(nil)
	m.offset = 5
	out := send(m, "g").(ReferenceModel)
	if out.offset != 5 {
		t.Fatalf("single g should not move; offset=%d", out.offset)
	}
	if !out.pendingG {
		t.Fatalf("single g should arm pendingG")
	}
	out = send(out, "g").(ReferenceModel)
	if out.offset != 0 {
		t.Fatalf("gg should jump to top; offset=%d", out.offset)
	}
}

func TestGInterruptedDoesNotJump(t *testing.T) {
	m := sampleRef(nil)
	m.offset = 5
	out := send(m, "g", "j", "g").(ReferenceModel)
	if out.offset == 0 {
		t.Fatalf("g j g should not jump to top; offset=%d", out.offset)
	}
	if !out.pendingG {
		t.Fatalf("trailing g should re-arm pendingG, not jump")
	}
}

func TestSearchJumpsAndCounts(t *testing.T) {
	m := sampleRef(nil)
	out := send(m, "/", "v", "e", "r", "t").(ReferenceModel)
	if !out.searching {
		t.Fatalf("should still be searching")
	}
	if out.query != "vert" {
		t.Fatalf("query=%q", out.query)
	}
	matches := out.searchMatchLines()
	if len(matches) != 1 {
		t.Fatalf("expected 1 match for 'vert', got %d", len(matches))
	}
	// The view should have scrolled so the match is visible.
	if out.offset != matches[0] {
		t.Fatalf("offset %d not at match line %d", out.offset, matches[0])
	}
	// Accept, then n/N should still work.
	out = send(out, "enter").(ReferenceModel)
	if out.searching {
		t.Fatalf("enter should accept the search")
	}
	if out.query != "vert" {
		t.Fatalf("accepted query should persist")
	}
	// Highlight should appear in the rendered view.
	view := out.View()
	if !strings.Contains(view, "vert") {
		t.Fatalf("view missing matched text")
	}
}

func TestSearchQueryTakesSpaces(t *testing.T) {
	out := send(sampleRef(nil), "/", "a", " ", "l").(ReferenceModel)
	if out.query != "a l" {
		t.Fatalf("query=%q, want %q", out.query, "a l")
	}
	if matches := out.searchMatchLines(); len(matches) != 1 {
		t.Fatalf("expected 1 match for 'a l' (delete a line), got %d", len(matches))
	}
}

func TestSearchNextWraps(t *testing.T) {
	m := sampleRef(nil)
	out := send(m, "/", "s", "p", "l", "i", "t").(ReferenceModel) // matches both split cards
	matches := out.searchMatchLines()
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches for 'split', got %d", len(matches))
	}
	out = send(out, "enter").(ReferenceModel)
	first := out.matchIdx
	out = send(out, "n").(ReferenceModel)
	if out.matchIdx == first {
		t.Fatalf("n did not advance match")
	}
	out = send(out, "n").(ReferenceModel)
	if out.matchIdx != first {
		t.Fatalf("n should wrap back to first")
	}
}

func TestSearchCancelRestores(t *testing.T) {
	m := sampleRef(nil)
	m.offset = 2
	out := send(m, "/", "d", "d").(ReferenceModel)
	out = send(out, "esc").(ReferenceModel)
	if out.searching || out.query != "" {
		t.Fatalf("esc should cancel search")
	}
	if out.offset != 2 {
		t.Fatalf("esc should restore pre-search offset; got %d", out.offset)
	}
}

func TestReferenceCardLineBadgesOnlyInformativeModes(t *testing.T) {
	for mode, wantBadge := range map[core.Mode]bool{
		core.ModeNormal: false, core.ModeAny: false,
		core.ModeInsert: true, core.ModeExplorer: true, core.ModePicker: true,
	} {
		line := referenceCardLine(core.Card{Mode: mode, Keys: "a", Description: "d"}, 4, 0, "")
		if got := strings.Contains(line, "["+string(mode)+"]"); got != wantBadge {
			t.Errorf("%s card line %q: badge shown = %v, want %v", mode, line, got, wantBadge)
		}
	}
}
