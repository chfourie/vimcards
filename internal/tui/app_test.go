package tui

import (
	"image/color"
	"testing"

	tea "charm.land/bubbletea/v2"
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

func TestTheAppLearnsWhetherTheTerminalHasTheKittyKeyboardProtocol(t *testing.T) {
	const disambiguateEscapeCodes = 1

	started := newApp(sampleMenu(core.ActivityDeckRun))
	if started.kittyKeyboard {
		t.Fatal("a terminal that has not answered should count as lacking the protocol")
	}

	answered, _ := started.Update(tea.KeyboardEnhancementsMsg{Flags: disambiguateEscapeCodes})
	if !answered.(app).kittyKeyboard {
		t.Fatal("a terminal answering with key disambiguation on has the protocol")
	}

	inDrill, _ := answered.Update(key("enter"))
	if _, ok := inDrill.(app).screen.(Model); !ok {
		t.Fatalf("setup: enter on the menu gave %T, want a Deck Run", inDrill.(app).screen)
	}
	if !inDrill.(app).kittyKeyboard {
		t.Error("what was learned about the terminal should last the session, across screens")
	}

	refused, _ := started.Update(tea.KeyboardEnhancementsMsg{Flags: 0})
	if refused.(app).kittyKeyboard {
		t.Error("a terminal answering with no enhancements on lacks the protocol")
	}
}
