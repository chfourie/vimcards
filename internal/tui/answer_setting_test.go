package tui

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

// savedAnswers records every Answer the menu asked to have saved.
type savedAnswers struct{ all []core.Answer }

func (s *savedAnswers) save(answer core.Answer) { s.all = append(s.all, answer) }

// answerMenu is the sample menu with activity selected, answer remembered
// from the last run, and the cursor on the Answer row.
func answerMenu(activity core.Activity, answer core.Answer) (SetupModel, *savedAnswers) {
	saved := &savedAnswers{}
	menu := sampleMenu(activity).WithAnswer(answer, saved.save)
	return send(menu, "j", "j").(SetupModel), saved
}

// answerRow is the line of the menu that shows the Answer setting.
func answerRow(t *testing.T, menu Screen) string {
	t.Helper()
	for _, line := range strings.Split(menu.View(), "\n") {
		if strings.Contains(line, "Answer") {
			return line
		}
	}
	t.Fatalf("the menu has no Answer row:\n%s", menu.View())
	return ""
}

var drillingActivities = []core.Activity{core.ActivityDeckRun, core.ActivityEndless, core.ActivityDailyReview}

func TestTheMenuOffersTheAnswerSettingForEveryActivityThatDrills(t *testing.T) {
	for _, activity := range drillingActivities {
		typing, _ := answerMenu(activity, core.AnswerType)
		if row := answerRow(t, typing); !strings.Contains(row, "● type") || !strings.Contains(row, "○ flip") {
			t.Errorf("%s: the Answer row should offer type, selected, and flip, got %q", activity, row)
		}

		flipping, _ := answerMenu(activity, core.AnswerFlip)
		if row := answerRow(t, flipping); !strings.Contains(row, "○ type") || !strings.Contains(row, "● flip") {
			t.Errorf("%s: the Answer row should offer type and flip, selected, got %q", activity, row)
		}
	}
}

func TestAMenuNotToldTheAnswerSettingAnswersByTyping(t *testing.T) {
	if row := answerRow(t, sampleMenu(core.ActivityDeckRun)); !strings.Contains(row, "● type") {
		t.Errorf("the Answer row should default to type, got %q", row)
	}
}

func TestTheAnswerRowCyclesBetweenTypeAndFlipAndSavesEachChoice(t *testing.T) {
	for _, activity := range drillingActivities {
		for _, key := range []string{"l", "right", "h", "left", " "} {
			var menu Screen
			menu, saved := answerMenu(activity, core.AnswerType)

			menu = send(menu, key)
			if row := answerRow(t, menu); !strings.Contains(row, "● flip") {
				t.Errorf("%s: %q on the Answer row should choose flip, got %q", activity, key, row)
			}
			menu = send(menu, key)
			if row := answerRow(t, menu); !strings.Contains(row, "● type") {
				t.Errorf("%s: %q on the Answer row a second time should choose type again, got %q", activity, key, row)
			}

			if want := []core.Answer{core.AnswerFlip, core.AnswerType}; !slices.Equal(saved.all, want) {
				t.Errorf("%s: %q twice saved %v, want %v", activity, key, saved.all, want)
			}
		}
	}
}

func TestTheMenuDoesNotOfferTheAnswerSettingForTheReference(t *testing.T) {
	var menu Screen
	menu, saved := answerMenu(core.ActivityReference, core.AnswerFlip)

	row := answerRow(t, menu)
	if strings.Contains(row, "●") || !strings.Contains(row, "not used by Reference") {
		t.Errorf("the Answer row should be marked as not used by the Reference with nothing selected, got %q", row)
	}

	menu = send(menu, "l", "h", "right", "left", " ")
	if len(saved.all) != 0 {
		t.Errorf("the Answer row changed the setting to %v while the Reference was selected", saved.all)
	}
	deckRun := send(menu, "k", "k", "l")
	if row := answerRow(t, deckRun); !strings.Contains(row, "● flip") {
		t.Errorf("the Answer setting should still be flip once a drill is selected, got %q", row)
	}
}

func TestTheMenusHelpExplainsTheAnswerSetting(t *testing.T) {
	shows(t, send(sampleMenu(core.ActivityDeckRun), "?"), "answer", "type the keys", "flip")
}

// drillsFromTheMenu starts every drill from the sample menu with answer
// chosen, each on its first card. The Daily Review has pulled a Ration; the
// practice round follows a Daily Review whose two New cards were got.
func drillsFromTheMenu(t *testing.T, answer core.Answer) map[string]Screen {
	t.Helper()
	dailyIO := DailyReviewIO{
		Today:        func() core.Date { return practiceDay },
		LoadProgress: func() (core.Progress, error) { return core.Progress{}, nil },
		SaveProgress: func(core.Progress) error { return nil },
	}
	start := func(activity core.Activity) Screen {
		menu := sampleMenu(activity).WithAnswer(answer, nil).WithDailyReview(dailyIO, 5, nil)
		return send(menu, "enter")
	}
	todaysKeys := send(start(core.ActivityDailyReview), pullNextRationKey)
	for range 2 {
		card, _ := todaysKeys.(DailyReviewModel).review.Current()
		if answer == core.AnswerType {
			todaysKeys = send(send(todaysKeys, strings.Split(card.Keys, "")...), " ")
		} else {
			todaysKeys = send(todaysKeys, " ", "y")
		}
	}
	if !todaysKeys.(DailyReviewModel).review.Done() {
		t.Fatalf("setup: the Daily Review's two cards were not both got with Answer %s", answer)
	}
	return map[string]Screen{
		"a Deck Run":       start(core.ActivityDeckRun),
		"Endless Mode":     start(core.ActivityEndless),
		"a Daily Review":   send(start(core.ActivityDailyReview), pullNextRationKey),
		"a practice round": send(todaysKeys, practiseTodaysKeysKey),
	}
}

func TestWithAnswerTypeEveryDrillStartedFromTheMenuTakesTypedAnswers(t *testing.T) {
	for name, drill := range drillsFromTheMenu(t, core.AnswerType) {
		t.Run(name, func(t *testing.T) {
			shows(t, drill, "type the keys", "ctrl+c")
			hides(t, drill, "flip")
			if paused := press(drill, "ctrl+c"); !paused.showsPause() {
				t.Error("ctrl+c should pause the Typed answer")
			}
		})
	}
}

func TestWithAnswerFlipEveryDrillStartedFromTheMenuFlipsAsBeforeTypedAnswers(t *testing.T) {
	for name, drill := range drillsFromTheMenu(t, core.AnswerFlip) {
		t.Run(name, func(t *testing.T) {
			shows(t, drill, "space/enter", "flip")
			hides(t, drill, "type the keys", "ctrl+c", "pause")

			if typed := send(drill, "z", "k", "w", "d"); typed.View() != drill.View() {
				t.Errorf("keys that are no control changed the screen, want them ignored:\n%s", typed.View())
			}
			if quit := press(drill, "ctrl+c"); !quit.quits() || quit.showsPause() {
				t.Error("ctrl+c should quit: there is no Typed answer to pause")
			}

			help := send(drill, "?")
			shows(t, help, "flip", "toggle this help")
			hides(t, help, "type the keys", "ctrl+c", "<C-[>", "Alternate")

			flipped := send(drill, " ")
			hides(t, flipped, "you typed", "type the keys")
			if name == "Endless Mode" {
				shows(t, flipped, "next card")
			} else {
				shows(t, flipped, "got it", "missed it")
				if graded := send(flipped, "n"); !strings.Contains(graded.View(), "1 re-queued") {
					t.Errorf("n should Self-grade the flipped card as missed:\n%s", graded.View())
				}
			}
		})
	}
}

func TestADailyReviewOpenedDirectlyAnswersItsCardsPerTheAnswerSetting(t *testing.T) {
	dailyIO := DailyReviewIO{
		Today:        func() core.Date { return practiceDay },
		LoadProgress: func() (core.Progress, error) { return core.Progress{}, nil },
		SaveProgress: func(core.Progress) error { return nil },
	}
	hints := map[core.Answer]string{core.AnswerType: "type the keys", core.AnswerFlip: "flip"}
	for answer, hint := range hints {
		review, err := StartDailyReview(practiceDeck(), dailyIO, 3, answer, rand.NewPCG(1, 2))
		if err != nil {
			t.Fatal(err)
		}
		card := send(review, pullNextRationKey)
		shows(t, card, hint)
		for other, otherHint := range hints {
			if other != answer {
				hides(t, card, otherHint)
			}
		}
	}
}
