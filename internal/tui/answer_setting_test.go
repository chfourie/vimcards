package tui

import (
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
