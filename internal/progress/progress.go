// Package progress persists the user's Progress in a single file in the
// config directory, alongside the settings. Unlike settings, Progress is not
// a convenience: a file that cannot be parsed is an error, never silently
// replaced by empty Progress.
package progress

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/chfourie/vimcards/internal/core"
)

const FileName = "progress.yaml"

func Path(configDir string) string { return filepath.Join(configDir, FileName) }

type file struct {
	Cards []entry `yaml:"cards"`
}

type entry struct {
	Mode       core.Mode `yaml:"mode"`
	Keys       string    `yaml:"keys"`
	Box        int       `yaml:"box"`
	Due        string    `yaml:"due"`
	Introduced string    `yaml:"introduced"`
}

// Load reads Progress from the config directory. A missing file is empty
// Progress.
func Load(configDir string) (core.Progress, error) {
	path := Path(configDir)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return core.Progress{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("could not read progress file %s: %w", path, err)
	}

	progress, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return progress, nil
}

func parse(data []byte) (core.Progress, error) {
	var parsed file
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&parsed); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("progress is not valid: %w", err)
	}

	progress := make(core.Progress, len(parsed.Cards))
	for i, e := range parsed.Cards {
		id, card, err := e.progress()
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i+1, err)
		}
		if _, listed := progress[id]; listed {
			return nil, fmt.Errorf("entry %d: %s %q is listed twice", i+1, id.Mode, id.Keys)
		}
		progress[id] = card
	}
	return progress, nil
}

func (e entry) progress() (core.Identity, core.CardProgress, error) {
	fail := func(err error) (core.Identity, core.CardProgress, error) {
		return core.Identity{}, core.CardProgress{}, err
	}
	switch {
	case e.Mode == "":
		return fail(fmt.Errorf("missing required field %q", "mode"))
	case e.Keys == "":
		return fail(fmt.Errorf("missing required field %q", "keys"))
	case e.Box < core.LowestBox || e.Box > core.HighestBox:
		return fail(fmt.Errorf("box %d is outside %d to %d", e.Box, core.LowestBox, core.HighestBox))
	}
	due, err := core.ParseDate(e.Due)
	if err != nil {
		return fail(fmt.Errorf("due: %w", err))
	}
	introduced, err := core.ParseDate(e.Introduced)
	if err != nil {
		return fail(fmt.Errorf("introduced: %w", err))
	}
	return core.Identity{Mode: e.Mode, Keys: e.Keys},
		core.CardProgress{Box: e.Box, Due: due, Introduced: introduced}, nil
}

// Save writes every entry of p, whether or not its card is in the current
// Deck, replacing the progress file in one step so an interrupted write
// cannot damage it.
func Save(configDir string, p core.Progress) error {
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return fmt.Errorf("could not create config directory %s: %w", configDir, err)
	}

	entries := make([]entry, 0, len(p))
	for id, card := range p {
		entries = append(entries, entry{
			Mode: id.Mode, Keys: id.Keys,
			Box: card.Box, Due: card.Due.String(), Introduced: card.Introduced.String(),
		})
	}
	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Or(cmp.Compare(a.Mode, b.Mode), cmp.Compare(a.Keys, b.Keys))
	})
	data, err := yaml.Marshal(file{Cards: entries})
	if err != nil {
		return err
	}

	path := Path(configDir)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("could not write progress file %s: %w", path, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("could not write progress file %s: %w", path, err)
	}
	return nil
}
