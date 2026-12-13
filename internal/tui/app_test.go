package tui

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/chfourie/vimcards/internal/core"
)

func sameColour(a, b color.Color) bool {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

func TestColoursFollowTheTerminalBackground(t *testing.T) {
	t.Cleanup(func() { darkBackground = true })

	darkBackground = false
	if !sameColour(accent, lipgloss.Color(accent.Light)) {
		t.Error("on a light background the accent should be its light colour")
	}

	darkBackground = true
	if !sameColour(accent, lipgloss.Color(accent.Dark)) {
		t.Error("on a dark background the accent should be its dark colour")
	}
}

func TestTheAppAsksTheTerminalToSayWhatAShiftedKeyTypes(t *testing.T) {
	view := newApp(sampleMenu(core.ActivityDeckRun)).View()

	if !view.KeyboardEnhancements.ReportAlternateKeys {
		t.Error("the app should ask for alternate keys, so <C-^> arrives as more than ctrl+shift+6")
	}
}
