package progress

import (
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chfourie/vimcards/internal/core"
)

func sampleProgress() core.Progress {
	return core.Progress{
		{Mode: core.ModeNormal, Keys: "ciw"}: {
			Box:        2,
			Due:        core.NewDate(2026, time.March, 3),
			Introduced: core.NewDate(2026, time.March, 1),
		},
		{Mode: core.ModeVisual, Keys: "ciw"}: {
			Box:        5,
			Due:        core.NewDate(2027, time.January, 1),
			Introduced: core.NewDate(2026, time.December, 16),
		},
		{Mode: core.ModeCommand, Keys: ":%s/old/new/g # \"quoted\": yes"}: {
			Box:        1,
			Due:        core.NewDate(2026, time.March, 2),
			Introduced: core.NewDate(2026, time.March, 1),
		},
	}
}

func TestLoadYieldsEmptyProgressWhenNoFileExists(t *testing.T) {
	p, err := Load(filepath.Join(t.TempDir(), "vimcards")) // dir does not exist

	if err != nil {
		t.Fatalf("Load with no progress file returned error: %v", err)
	}
	if len(p) != 0 {
		t.Errorf("Load with no progress file = %+v, want empty Progress", p)
	}
}

func TestSaveThenLoadRoundTripsProgress(t *testing.T) {
	dir := t.TempDir()
	saved := sampleProgress()

	if err := Save(dir, saved); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	loaded, err := Load(dir)

	if err != nil {
		t.Fatalf("Load after Save returned error: %v", err)
	}
	if !maps.Equal(loaded, saved) {
		t.Errorf("Load after Save = %+v, want %+v", loaded, saved)
	}
}

func TestSaveCreatesTheConfigDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "vimcards") // does not exist yet

	if err := Save(dir, sampleProgress()); err != nil {
		t.Fatalf("Save into a missing directory returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, FileName)); err != nil {
		t.Errorf("expected progress file to exist: %v", err)
	}
}

func TestLoadReadsAHandReadableFile(t *testing.T) {
	dir := t.TempDir()
	src := `cards:
  - mode: normal
    keys: ciw
    box: 3
    due: 2026-03-07
    introduced: "2026-03-01"
`
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	loaded, err := Load(dir)

	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	want := core.Progress{{Mode: core.ModeNormal, Keys: "ciw"}: {
		Box:        3,
		Due:        core.NewDate(2026, time.March, 7),
		Introduced: core.NewDate(2026, time.March, 1),
	}}
	if !maps.Equal(loaded, want) {
		t.Errorf("Load = %+v, want %+v", loaded, want)
	}
}

func TestLoadOfAFileThatCannotBeParsedIsAnErrorAndLeavesItUntouched(t *testing.T) {
	entry := func(box, due, introduced string) string {
		return "cards:\n  - mode: normal\n    keys: ciw\n    box: " + box +
			"\n    due: " + due + "\n    introduced: " + introduced + "\n"
	}
	damaged := map[string]string{
		"not YAML":                "cards: [::",
		"cards is not a list":     "cards: all of them\n",
		"Box below 1":             entry("0", "2026-03-07", "2026-03-01"),
		"Box above 5":             entry("6", "2026-03-07", "2026-03-01"),
		"Box is not a number":     entry("high", "2026-03-07", "2026-03-01"),
		"Due is not a date":       entry("2", "next week", "2026-03-01"),
		"Due is missing":          "cards:\n  - mode: normal\n    keys: ciw\n    box: 2\n    introduced: 2026-03-01\n",
		"introduced is no date":   entry("2", "2026-03-07", "2026-02-30"),
		"keys are missing":        "cards:\n  - mode: normal\n    box: 2\n    due: 2026-03-07\n    introduced: 2026-03-01\n",
		"mode is missing":         "cards:\n  - keys: ciw\n    box: 2\n    due: 2026-03-07\n    introduced: 2026-03-01\n",
		"same card listed twice":  entry("2", "2026-03-07", "2026-03-01") + "  - mode: normal\n    keys: ciw\n    box: 4\n    due: 2026-03-09\n    introduced: 2026-03-01\n",
		"unknown top-level field": "boxes: []\n",
	}
	for name, content := range damaged {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, FileName)
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatalf("setup: %v", err)
			}

			_, err := Load(dir)

			if err == nil {
				t.Fatal("Load of a damaged progress file should return an error")
			}
			if !strings.Contains(err.Error(), path) {
				t.Errorf("error should name the file %s, got: %v", path, err)
			}
			after, readErr := os.ReadFile(path)
			if readErr != nil || string(after) != content {
				t.Errorf("the damaged file must be left untouched, got %q (%v)", after, readErr)
			}
		})
	}
}

func TestLoadOfAnEmptyFileYieldsEmptyProgress(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), nil, 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	p, err := Load(dir)

	if err != nil || len(p) != 0 {
		t.Errorf("Load of an empty file = %+v, %v; want empty Progress, nil", p, err)
	}
}

func TestSavingAfterAReviewKeepsProgressForCardsNotInTheCurrentDeck(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, sampleProgress()); err != nil {
		t.Fatalf("setup: %v", err)
	}
	deck := core.Deck{{Mode: core.ModeNormal, Keys: "dd", Description: "delete a line"}}
	today := core.NewDate(2026, time.March, 1)

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	review := core.NewDailyReview(deck, loaded, today, 15, core.AnswerFlip, rand.NewPCG(1, 2))
	review.PullNextRation()
	review.Flip()
	review.Grade(true)
	if err := Save(dir, review.Progress()); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	reloaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load after the review returned error: %v", err)
	}

	want := sampleProgress()
	want[core.Identity{Mode: core.ModeNormal, Keys: "dd"}] = core.CardProgress{
		Box:        2,
		Due:        core.NewDate(2026, time.March, 3),
		Introduced: today,
	}
	if !maps.Equal(reloaded, want) {
		t.Errorf("Progress after the review = %+v, want the reviewed card added to the untouched rest: %+v", reloaded, want)
	}
}

func TestSaveReplacesTheFileAndLeavesNothingElseBehind(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, sampleProgress()); err != nil {
		t.Fatalf("setup: %v", err)
	}

	if err := Save(dir, core.Progress{}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	if loaded, err := Load(dir); err != nil || len(loaded) != 0 {
		t.Errorf("Load after saving empty Progress = %+v, %v; want empty, nil", loaded, err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != FileName {
		t.Errorf("config directory should hold only %s, got %v (%v)", FileName, files, err)
	}
}
