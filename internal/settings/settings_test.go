package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

func TestLoadReturnsDefaultsWhenNoFileExists(t *testing.T) {
	s := Load(filepath.Join(t.TempDir(), "vimcards")) // dir does not exist
	if !reflect.DeepEqual(s, Default()) {
		t.Errorf("Load with no settings file = %+v, want defaults %+v", s, Default())
	}
}

func TestDefaultIsDeckRunDescriptionWholeDeck(t *testing.T) {
	d := Default()
	if d.Activity != core.ActivityDeckRun {
		t.Errorf("default activity = %q, want %q", d.Activity, core.ActivityDeckRun)
	}
	if d.FirstSide != core.FirstSideDescription {
		t.Errorf("default first side = %q, want %q", d.FirstSide, core.FirstSideDescription)
	}
	if d.Layout != core.LayoutFlat {
		t.Errorf("default layout = %q, want %q", d.Layout, core.LayoutFlat)
	}
	if len(d.Categories) != 0 {
		t.Errorf("default scope = %v, want empty (whole deck)", d.Categories)
	}
}

func TestSaveThenLoadRoundTripsLastUsedSettings(t *testing.T) {
	dir := t.TempDir()
	saved := Settings{
		Activity:   core.ActivityEndless,
		FirstSide:  core.FirstSideRandom,
		Answer:     core.AnswerFlip,
		Layout:     core.LayoutFlat,
		Categories: []string{"visual mode", "windows/panes"},
		Ration:     20,
	}
	if err := Save(dir, saved); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if got := Load(dir); !reflect.DeepEqual(got, saved) {
		t.Errorf("Load after Save = %+v, want %+v", got, saved)
	}
}

func TestSaveThenLoadRoundTripsReferenceActivity(t *testing.T) {
	dir := t.TempDir()
	saved := Settings{
		Activity:   core.ActivityReference,
		FirstSide:  core.FirstSideDescription,
		Answer:     core.AnswerType,
		Layout:     core.LayoutTwoPane,
		Categories: []string{"motions"},
		Ration:     5,
	}
	if err := Save(dir, saved); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if got := Load(dir); !reflect.DeepEqual(got, saved) {
		t.Errorf("Load after Save = %+v, want %+v", got, saved)
	}
}

func TestSaveThenLoadRoundTripsDailyReviewActivity(t *testing.T) {
	dir := t.TempDir()
	saved := Settings{
		Activity:   core.ActivityDailyReview,
		FirstSide:  core.FirstSideKeys,
		Answer:     core.AnswerFlip,
		Layout:     core.LayoutFlat,
		Categories: []string{"motions"},
		Ration:     50,
	}
	if err := Save(dir, saved); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if got := Load(dir); !reflect.DeepEqual(got, saved) {
		t.Errorf("Load after Save = %+v, want %+v", got, saved)
	}
}

func TestLoadReadsDailyReviewActivityFromAHandWrittenFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte("activity: daily-review\n"), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if s := Load(dir); s.Activity != core.ActivityDailyReview {
		t.Errorf("activity = %q, want %q", s.Activity, core.ActivityDailyReview)
	}
}

func TestSaveThenLoadRoundTripsReferenceLayout(t *testing.T) {
	dir := t.TempDir()
	for _, layout := range []core.Layout{core.LayoutFlat, core.LayoutTwoPane} {
		saved := Settings{
			Activity:  core.ActivityReference,
			FirstSide: core.FirstSideDescription,
			Layout:    layout,
		}
		if err := Save(dir, saved); err != nil {
			t.Fatalf("Save returned error: %v", err)
		}
		if got := Load(dir); got.Layout != layout {
			t.Errorf("Load after Save layout = %q, want %q", got.Layout, layout)
		}
	}
}

func TestLoadDegradesInvalidLayoutToFlat(t *testing.T) {
	dir := t.TempDir()
	src := "activity: reference\nlayout: cheat-sheet\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if s := Load(dir); s.Layout != core.LayoutFlat {
		t.Errorf("invalid layout should degrade to flat, got %q", s.Layout)
	}
}

func TestLoadReadsPreRenameStyleKeyBackwardCompatibly(t *testing.T) {
	dir := t.TempDir()
	// A settings file written before the "drill style" -> "activity" rename,
	// carrying the old "style" key.
	src := "style: endless\nfirst-side: keys\ncategories:\n  - marks\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	s := Load(dir)
	if s.Activity != core.ActivityEndless {
		t.Errorf("pre-rename style key should load as activity, got %q", s.Activity)
	}
	if s.FirstSide != core.FirstSideKeys {
		t.Errorf("first side should load, got %q", s.FirstSide)
	}
	if !reflect.DeepEqual(s.Categories, []string{"marks"}) {
		t.Errorf("categories should load, got %v", s.Categories)
	}
}

func TestLoadPrefersNewActivityKeyOverOldStyleKey(t *testing.T) {
	dir := t.TempDir()
	// Both keys present (e.g. a hand-edited file): the new one wins.
	src := "activity: endless\nstyle: deck-run\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if s := Load(dir); s.Activity != core.ActivityEndless {
		t.Errorf("new activity key should win, got %q", s.Activity)
	}
}

func TestSaveWritesNewActivityKey(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, Settings{Activity: core.ActivityEndless, FirstSide: core.FirstSideKeys}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if got := string(data); !strings.Contains(got, "activity: endless") {
		t.Errorf("saved file should use the activity key, got:\n%s", got)
	}
}

func TestSaveCreatesTheConfigDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "vimcards") // does not exist yet
	if err := Save(dir, Default()); err != nil {
		t.Fatalf("Save into a missing directory returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, FileName)); err != nil {
		t.Errorf("expected settings file to exist: %v", err)
	}
}

func TestLoadDegradesToDefaultsOnMalformedYAML(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte("style: [::"), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if s := Load(dir); !reflect.DeepEqual(s, Default()) {
		t.Errorf("Load of malformed settings = %+v, want defaults", s)
	}
}

func TestLoadDegradesInvalidFieldsIndividually(t *testing.T) {
	dir := t.TempDir()
	src := "style: turbo\nfirst-side: keys\ncategories:\n  - marks\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	s := Load(dir)
	if s.Activity != core.ActivityDeckRun {
		t.Errorf("invalid activity should degrade to default, got %q", s.Activity)
	}
	if s.FirstSide != core.FirstSideKeys {
		t.Errorf("valid first side should survive an invalid sibling, got %q", s.FirstSide)
	}
	if !reflect.DeepEqual(s.Categories, []string{"marks"}) {
		t.Errorf("categories should survive, got %v", s.Categories)
	}
}

func TestScopeWithinKeepsCategoriesStillInTheDeck(t *testing.T) {
	s := Settings{Categories: []string{"marks", "motions"}}
	got := s.ScopeWithin([]string{"marks", "motions", "tabs"})
	if !reflect.DeepEqual(got, []string{"marks", "motions"}) {
		t.Errorf("ScopeWithin = %v, want [marks motions]", got)
	}
}

func TestScopeWithinDropsCategoriesNoLongerInTheDeck(t *testing.T) {
	s := Settings{Categories: []string{"marks", "deleted category"}}
	got := s.ScopeWithin([]string{"marks", "tabs"})
	if !reflect.DeepEqual(got, []string{"marks"}) {
		t.Errorf("ScopeWithin = %v, want [marks]", got)
	}
}

func TestScopeWithinDegradesToWholeDeckWhenNothingSurvives(t *testing.T) {
	s := Settings{Categories: []string{"deleted", "also deleted"}}
	if got := s.ScopeWithin([]string{"marks", "tabs"}); got != nil {
		t.Errorf("ScopeWithin = %v, want nil (whole deck)", got)
	}
}

func TestScopeWithinEmptyScopeStaysWholeDeck(t *testing.T) {
	if got := (Settings{}).ScopeWithin([]string{"marks"}); got != nil {
		t.Errorf("ScopeWithin = %v, want nil (whole deck)", got)
	}
}

func TestDefaultRationIsFifteen(t *testing.T) {
	if got := Default().Ration; got != 15 {
		t.Errorf("default Ration = %d, want 15", got)
	}
}

func TestSaveThenLoadRoundTripsTheRation(t *testing.T) {
	dir := t.TempDir()
	saved := Default()
	saved.Ration = 35
	if err := Save(dir, saved); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if got := Load(dir); got.Ration != 35 {
		t.Errorf("Load after Save Ration = %d, want 35", got.Ration)
	}
}

func TestLoadGivesTheDefaultRationToASettingsFileWrittenBeforeIt(t *testing.T) {
	dir := t.TempDir()
	src := "activity: endless\nfirst-side: keys\nlayout: two-pane\ncategories:\n  - marks\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	want := Settings{
		Activity:   core.ActivityEndless,
		FirstSide:  core.FirstSideKeys,
		Answer:     core.AnswerType,
		Layout:     core.LayoutTwoPane,
		Categories: []string{"marks"},
		Ration:     15,
	}
	if got := Load(dir); !reflect.DeepEqual(got, want) {
		t.Errorf("Load of a pre-Ration file = %+v, want %+v", got, want)
	}
}

func TestLoadDegradesAnInvalidRationToTheDefault(t *testing.T) {
	for _, ration := range []string{"0", "3", "55", "-5", "12", "lots"} {
		dir := t.TempDir()
		src := "first-side: keys\nration: " + ration + "\n"
		if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
			t.Fatalf("setup: %v", err)
		}
		s := Load(dir)
		if s.Ration != 15 {
			t.Errorf("ration %s should degrade to 15, got %d", ration, s.Ration)
		}
		if s.FirstSide != core.FirstSideKeys {
			t.Errorf("ration %s: valid first side should survive, got %q", ration, s.FirstSide)
		}
	}
}

func TestSaveThenLoadRoundTripsDisabledPacks(t *testing.T) {
	dir := t.TempDir()
	saved := Default()
	saved.DisabledPacks = []string{"lazyvim", "work"}
	if err := Save(dir, saved); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if got := Load(dir); !reflect.DeepEqual(got, saved) {
		t.Errorf("Load after Save = %+v, want %+v", got, saved)
	}
}

func TestLoadReadsDisabledPacksFromAHandWrittenFile(t *testing.T) {
	dir := t.TempDir()
	src := "activity: deck-run\ndisabled-packs:\n  - lazyvim\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if got := Load(dir).DisabledPacks; !reflect.DeepEqual(got, []string{"lazyvim"}) {
		t.Errorf("DisabledPacks = %v, want [lazyvim]", got)
	}
}

func TestLoadOfAFileWrittenBeforePacksDisablesNothing(t *testing.T) {
	dir := t.TempDir()
	src := "activity: endless\nfirst-side: keys\nlayout: two-pane\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	s := Load(dir)
	if len(s.DisabledPacks) != 0 {
		t.Errorf("DisabledPacks = %v, want none", s.DisabledPacks)
	}
	if s.Activity != core.ActivityEndless || s.FirstSide != core.FirstSideKeys || s.Layout != core.LayoutTwoPane {
		t.Errorf("existing fields should load unchanged, got %+v", s)
	}
}

func TestTheDefaultAnswerIsType(t *testing.T) {
	if got := Default().Answer; got != core.AnswerType {
		t.Errorf("default Answer = %q, want %q", got, core.AnswerType)
	}
}

func TestSaveThenLoadRoundTripsTheAnswer(t *testing.T) {
	for _, answer := range []core.Answer{core.AnswerFlip, core.AnswerType} {
		dir := t.TempDir()
		saved := Default()
		saved.Answer = answer
		if err := Save(dir, saved); err != nil {
			t.Fatalf("Save returned error: %v", err)
		}
		if got := Load(dir); !reflect.DeepEqual(got, saved) {
			t.Errorf("Load after Save = %+v, want %+v", got, saved)
		}
	}
}

func TestLoadReadsTheAnswerFromAHandWrittenFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte("answer: flip\n"), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if got := Load(dir).Answer; got != core.AnswerFlip {
		t.Errorf("Answer = %q, want %q", got, core.AnswerFlip)
	}
}

func TestLoadOfAFileWrittenBeforeTheAnswerSettingAnswersByTyping(t *testing.T) {
	dir := t.TempDir()
	src := "activity: endless\nfirst-side: keys\nlayout: two-pane\nration: 20\ncategories:\n  - marks\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	want := Settings{
		Activity:   core.ActivityEndless,
		FirstSide:  core.FirstSideKeys,
		Answer:     core.AnswerType,
		Layout:     core.LayoutTwoPane,
		Categories: []string{"marks"},
		Ration:     20,
	}
	if got := Load(dir); !reflect.DeepEqual(got, want) {
		t.Errorf("Load of a file with no Answer entry = %+v, want %+v", got, want)
	}
}

func TestLoadDegradesAnInvalidAnswerToType(t *testing.T) {
	dir := t.TempDir()
	src := "first-side: keys\nanswer: shout\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	s := Load(dir)
	if s.Answer != core.AnswerType {
		t.Errorf("an invalid Answer should degrade to %q, got %q", core.AnswerType, s.Answer)
	}
	if s.FirstSide != core.FirstSideKeys {
		t.Errorf("valid first side should survive an invalid Answer, got %q", s.FirstSide)
	}
}
