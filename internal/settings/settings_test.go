package settings

import (
	"os"
	"path/filepath"
	"reflect"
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
	if d.Style != core.StyleDeckRun {
		t.Errorf("default style = %q, want %q", d.Style, core.StyleDeckRun)
	}
	if d.FirstSide != core.FirstSideDescription {
		t.Errorf("default first side = %q, want %q", d.FirstSide, core.FirstSideDescription)
	}
	if len(d.Categories) != 0 {
		t.Errorf("default scope = %v, want empty (whole deck)", d.Categories)
	}
}

func TestSaveThenLoadRoundTripsLastUsedSettings(t *testing.T) {
	dir := t.TempDir()
	saved := Settings{
		Style:      core.StyleEndless,
		FirstSide:  core.FirstSideRandom,
		Categories: []string{"visual mode", "windows/panes"},
	}
	if err := Save(dir, saved); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if got := Load(dir); !reflect.DeepEqual(got, saved) {
		t.Errorf("Load after Save = %+v, want %+v", got, saved)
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
	if s.Style != core.StyleDeckRun {
		t.Errorf("invalid style should degrade to default, got %q", s.Style)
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
