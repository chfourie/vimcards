// Package settings persists the user's last-used drill settings — activity,
// first side, answer, and category scope — in a small config file alongside the
// deck, so the setup menu can pre-fill them and the habitual drill is just
// `vimcards` + enter.
//
// Settings are a convenience, never a blocker: loading degrades field by
// field to defaults (a missing or malformed file, or an invalid value, is
// treated as "no preference"), and a saved scope naming categories that no
// longer exist in the deck degrades gracefully via ScopeWithin.
package settings

import (
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"

	"github.com/chfourie/vimcards/internal/core"
)

// FileName is the name of the settings file within the user's config
// directory, alongside the deck.
const FileName = "settings.yaml"

// Settings are the drill settings persisted between launches. An empty
// Categories list means the whole deck (the default scope). Answer is how a
// description-first card is answered, by typing or by flipping. Layout is the
// Reference's last-used presentation, restored so it opens the way it was
// left. Ration is how many New cards one pull of the Daily Review introduces.
// DisabledPacks names the Packs that are kept on disk but contribute nothing
// to the Deck.
type Settings struct {
	Activity      core.Activity  `yaml:"activity"`
	FirstSide     core.FirstSide `yaml:"first-side"`
	Answer        core.Answer    `yaml:"answer"`
	Layout        core.Layout    `yaml:"layout"`
	Categories    []string       `yaml:"categories,omitempty"`
	Ration        int            `yaml:"ration"`
	DisabledPacks []string       `yaml:"disabled-packs,omitempty"`
}

// Default is the out-of-the-box drill: a Deck Run, description side first,
// answered by typing, over the whole deck, with the Reference's flat layout.
func Default() Settings {
	return Settings{
		Activity:  core.ActivityDeckRun,
		FirstSide: core.FirstSideDescription,
		Answer:    core.DefaultAnswer,
		Layout:    core.LayoutFlat,
		Ration:    core.DefaultRation,
	}
}

// Load reads the last-used settings from configDir/settings.yaml. It never
// fails: a missing or unreadable file yields the defaults, and each invalid
// field degrades to its default individually so one bad value doesn't
// discard the rest.
func Load(configDir string) Settings {
	s := Default()

	data, err := os.ReadFile(filepath.Join(configDir, FileName))
	if err != nil {
		return s
	}

	var raw struct {
		Activity   string   `yaml:"activity"`
		Style      string   `yaml:"style"` // pre-rename key, read for backward compatibility
		FirstSide  string   `yaml:"first-side"`
		Answer     string   `yaml:"answer"`
		Layout     string   `yaml:"layout"`
		Categories []string `yaml:"categories"`
		Disabled   []string `yaml:"disabled-packs"`
		Ration     string   `yaml:"ration"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return s
	}

	// The activity was formerly persisted under "style"; fall back to it so
	// settings written before the rename keep their effective defaults.
	activity := raw.Activity
	if activity == "" {
		activity = raw.Style
	}
	if a, err := core.ParseActivity(activity); err == nil {
		s.Activity = a
	}
	if first, err := core.ParseFirstSide(raw.FirstSide); err == nil {
		s.FirstSide = first
	}
	if answer, err := core.ParseAnswer(raw.Answer); err == nil {
		s.Answer = answer
	}
	if layout, err := core.ParseLayout(raw.Layout); err == nil {
		s.Layout = layout
	}
	if ration, err := strconv.Atoi(raw.Ration); err == nil && core.ValidRation(ration) {
		s.Ration = ration
	}
	s.Categories = raw.Categories
	s.DisabledPacks = raw.Disabled
	return s
}

// Save writes s to configDir/settings.yaml as the last-used settings,
// creating the config directory if needed.
func Save(configDir string, s Settings) error {
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(configDir, FileName), data, 0o644)
}

// ScopeWithin resolves the saved category scope against the categories
// actually present in the deck: categories that no longer exist are dropped,
// and if nothing survives (or nothing was saved) the scope degrades to nil,
// the whole deck.
func (s Settings) ScopeWithin(available []string) []string {
	present := make(map[string]bool, len(available))
	for _, c := range available {
		present[c] = true
	}
	var scope []string
	for _, c := range s.Categories {
		if present[c] {
			scope = append(scope, c)
		}
	}
	return scope
}
