package deck

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/chfourie/vimcards/internal/core"
)

// FileName is the name of the user's deck file within their config
// directory.
const FileName = "deck.yaml"

// ConfigDir returns the vimcards config directory following XDG Base
// Directory conventions: $XDG_CONFIG_HOME/vimcards if $XDG_CONFIG_HOME is
// set, otherwise ~/.config/vimcards. Both frontends resolve the deck file
// through this same path, so the TUI and the (future) web frontend always
// share one deck.
func ConfigDir() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "vimcards"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine your home directory: %w", err)
	}
	return filepath.Join(home, ".config", "vimcards"), nil
}

// Load reads the user's deck from configDir/deck.yaml, seeding it from the
// embedded starter deck on first run. An existing deck file is never
// overwritten or re-seeded; every subsequent call reads exactly what is on
// disk, so user edits (added, changed, or removed cards) are what gets
// drilled.
//
// It returns the parsed deck, the path it was loaded from, and whether this
// call seeded the file. Parse errors from a malformed user deck are wrapped
// with the file path so the message points the user at the file to fix.
func Load(configDir string) (d core.Deck, path string, seeded bool, err error) {
	path = filepath.Join(configDir, FileName)

	if _, statErr := os.Stat(path); errors.Is(statErr, os.ErrNotExist) {
		if err := os.MkdirAll(configDir, 0o755); err != nil {
			return nil, path, false, fmt.Errorf("could not create config directory %s: %w", configDir, err)
		}
		if err := os.WriteFile(path, starterYAML, 0o644); err != nil {
			return nil, path, false, fmt.Errorf("could not write starter deck to %s: %w", path, err)
		}
		seeded = true
	} else if statErr != nil {
		return nil, path, false, fmt.Errorf("could not access deck file %s: %w", path, statErr)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, path, false, fmt.Errorf("could not read deck file %s: %w", path, err)
	}

	d, err = core.ParseDeck(data)
	if err != nil {
		return nil, path, false, fmt.Errorf("%s: %w", path, err)
	}
	return d, path, seeded, nil
}
