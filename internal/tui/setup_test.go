package tui

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

func TestSetupMenuShowsTheLoadNoticeUntilTheFirstKey(t *testing.T) {
	d := core.Deck{{Mode: core.ModeNormal, Description: "next word", Keys: "w", Categories: []string{"motions"}}}
	notice := "moved your deck file: it is now your vim Pack"
	m := NewSetup(d, rand.NewPCG(1, 2), core.ActivityDeckRun, core.FirstSideDescription, core.LayoutFlat, nil, nil).
		WithNotice(notice)

	if !strings.Contains(m.View(), notice) {
		t.Fatalf("the menu should open showing the notice, got:\n%s", m.View())
	}
	after := send(m, "j").(SetupModel)
	if strings.Contains(after.View(), notice) {
		t.Error("the notice should clear on the first key")
	}
}
