package tui

import (
	"image/color"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func sameColour(a, b color.Color) bool {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

func TestColoursFollowTheTerminalBackground(t *testing.T) {
	t.Cleanup(func() { darkBackground = true })
	a := newApp(sampleRef(nil))

	if cmd := a.Init(); cmd == nil || cmd() != tea.RequestBackgroundColor() {
		t.Fatal("the app should ask the terminal for its background colour at startup")
	}

	a.Update(tea.BackgroundColorMsg{Color: color.White})
	if !sameColour(accent, lipgloss.Color(accent.Light)) {
		t.Error("on a light background the accent should be its light colour")
	}

	a.Update(tea.BackgroundColorMsg{Color: color.Black})
	if !sameColour(accent, lipgloss.Color(accent.Dark)) {
		t.Error("on a dark background the accent should be its dark colour")
	}
}
