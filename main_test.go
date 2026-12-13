package main

import (
	"math/rand/v2"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/chfourie/vimcards/internal/core"
	"github.com/chfourie/vimcards/internal/settings"
	"github.com/chfourie/vimcards/internal/tui"
)

var testDeck = core.Deck{
	{Mode: core.ModeNormal, Description: "next word", Keys: "w", Categories: []string{"motions"}},
	{Mode: core.ModeNormal, Description: "delete a line", Keys: "dd", Categories: []string{"editing"}},
}

func noProgress() tui.DailyReviewIO {
	return tui.DailyReviewIO{
		Today:        func() core.Date { return core.NewDate(2026, 3, 1) },
		LoadProgress: func() (core.Progress, error) { return core.Progress{}, nil },
		SaveProgress: func(core.Progress) error { return nil },
	}
}

// rememberedAnswer is the settings a launch reads back after an earlier run
// saved answer.
func rememberedAnswer(t *testing.T, answer core.Answer) (configDir string, lastUsed settings.Settings) {
	t.Helper()
	configDir = t.TempDir()
	saved := settings.Default()
	saved.Answer = answer
	if err := settings.Save(configDir, saved); err != nil {
		t.Fatal(err)
	}
	return configDir, settings.Load(configDir)
}

func pressed(screen tui.Screen, keys ...rune) tui.Screen {
	for _, key := range keys {
		screen, _ = screen.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
	}
	return screen
}

func TestADrillOpenedDirectlyByAFlagAppliesTheRememberedAnswer(t *testing.T) {
	hints := map[core.Answer]string{core.AnswerType: "type the keys", core.AnswerFlip: "flip"}
	launches := []struct {
		flag     string
		activity core.Activity
		toACard  []rune
	}{
		{"-daily", core.ActivityDailyReview, []rune{'m'}},
		{"-endless", core.ActivityEndless, nil},
		{"-first description", core.ActivityDeckRun, nil},
	}
	for _, launch := range launches {
		for answer, hint := range hints {
			configDir, chosen := rememberedAnswer(t, answer)
			chosen.Activity = launch.activity

			screen, err := directScreen(testDeck, chosen, configDir, noProgress(), rand.NewPCG(1, 2))
			if err != nil {
				t.Fatal(err)
			}

			card := pressed(screen, launch.toACard...).View()
			if !strings.Contains(card, hint) {
				t.Errorf("%s with Answer %s remembered should show %q:\n%s", launch.flag, answer, hint, card)
			}
			for other, otherHint := range hints {
				if other != answer && strings.Contains(card, otherHint) {
					t.Errorf("%s with Answer %s remembered should not show %q:\n%s", launch.flag, answer, otherHint, card)
				}
			}
		}
	}
}

func answerRow(t *testing.T, menu tui.Screen) string {
	t.Helper()
	for _, line := range strings.Split(menu.View(), "\n") {
		if strings.Contains(line, "Answer") {
			return line
		}
	}
	t.Fatalf("the menu has no Answer row:\n%s", menu.View())
	return ""
}

func TestTheAnswerChosenOnTheMenuIsRestoredOnTheNextRun(t *testing.T) {
	configDir := t.TempDir()
	firstRun := settings.Default()
	firstRun.Ration = 30
	firstRun.DisabledPacks = []string{"lazyvim"}
	if err := settings.Save(configDir, firstRun); err != nil {
		t.Fatal(err)
	}
	menu := menuScreen(testDeck, settings.Load(configDir), configDir, noProgress(), rand.NewPCG(1, 2), "")
	if row := answerRow(t, menu); !strings.Contains(row, "● type") {
		t.Fatalf("setup: the first run's menu should answer by typing, got %q", row)
	}

	onTheAnswerRow := pressed(menu, 'j', 'j')
	pressed(onTheAnswerRow, 'l')

	want := firstRun
	want.Answer = core.AnswerFlip
	if got := settings.Load(configDir); got.Answer != want.Answer || got.Ration != want.Ration ||
		len(got.DisabledPacks) != 1 || got.Activity != want.Activity {
		t.Errorf("choosing flip saved %+v, want %+v", got, want)
	}
	nextRun := menuScreen(testDeck, settings.Load(configDir), configDir, noProgress(), rand.NewPCG(1, 2), "")
	if row := answerRow(t, nextRun); !strings.Contains(row, "● flip") {
		t.Errorf("the next run's menu should remember flip, got %q", row)
	}

	started, _ := pressed(nextRun, 'k', 'l').Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if view := started.View(); !strings.Contains(view, "flip") || strings.Contains(view, "type the keys") {
		t.Errorf("a drill started from the next run's menu should flip:\n%s", view)
	}
	if got := settings.Load(configDir); got.Answer != core.AnswerFlip || got.Activity != core.ActivityEndless {
		t.Errorf("starting Endless Mode saved %+v, want Endless Mode with the Answer still flip", got)
	}
}
