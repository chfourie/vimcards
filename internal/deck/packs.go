package deck

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/chfourie/vimcards/internal/settings"
)

const backupTimeLayout = "20060102-150405"

// PackPath is where the Pack called name lives in configDir, whether or not
// its file exists yet.
func PackPath(configDir, name string) string {
	return packPath(filepath.Join(configDir, PacksDirName), name)
}

// Enable makes the Pack called name contribute to the Deck. A shipped Pack
// with no file yet is first copied in from the embedded version; from then on
// only the user's file is read.
func Enable(configDir, name string) error {
	path := PackPath(configDir, name)
	exists, err := pathExists(path)
	if err != nil {
		return err
	}
	if !exists {
		embedded, shipped := shippedYAML(name)
		if !shipped {
			return fmt.Errorf("there is no Pack named %q", name)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("could not create packs directory %s: %w", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, embedded, 0o644); err != nil {
			return fmt.Errorf("could not write the %s Pack to %s: %w", name, path, err)
		}
	}
	return updateDisabled(configDir, func(disabled []string) []string {
		return slices.DeleteFunc(disabled, func(n string) bool { return n == name })
	})
}

// Disable keeps the Pack called name on disk but stops it contributing to the
// Deck. Disabling the last enabled Pack is refused, so the Deck is never left
// empty.
func Disable(configDir, name string) error {
	disabled := settings.Load(configDir).DisabledPacks
	if slices.Contains(disabled, name) {
		return nil
	}
	enabled, err := enabledPackNames(configDir, disabled)
	if err != nil {
		return err
	}
	if !slices.Contains(enabled, name) {
		return fmt.Errorf("the %s Pack is not enabled", name)
	}
	if len(enabled) == 1 {
		return fmt.Errorf("the %s Pack is the last one enabled: at least one Pack must stay enabled", name)
	}
	return updateDisabled(configDir, func(disabled []string) []string {
		return append(disabled, name)
	})
}

// Reset overwrites a shipped Pack's file with the embedded version, after
// copying the user's file to a timestamped backup beside it, and returns the
// backup's path. An existing backup is never overwritten. The backup's name does not end in the Pack file extension,
// so it is never read as a Pack. Own Packs have no shipped version to reset
// to and are refused.
func Reset(configDir, name string, now time.Time) (backupPath string, err error) {
	embedded, shipped := shippedYAML(name)
	if !shipped {
		return "", fmt.Errorf("the %s Pack is your own: only shipped Packs can be reset", name)
	}
	path := PackPath(configDir, name)
	current, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("could not read Pack file %s: %w", path, err)
	}
	backupPath, err = writeNewFile(path+".bak-"+now.Format(backupTimeLayout), current)
	if err != nil {
		return "", fmt.Errorf("could not back up %s: %w", path, err)
	}
	if err := os.WriteFile(path, embedded, 0o644); err != nil {
		return "", fmt.Errorf("could not write the shipped %s Pack to %s (your copy is in %s): %w", name, path, backupPath, err)
	}
	return backupPath, nil
}

// writeNewFile writes data to path, or to path with a numbered suffix when
// path is taken, never replacing an existing file.
func writeNewFile(path string, data []byte) (written string, err error) {
	for n := 1; ; n++ {
		candidate := path
		if n > 1 {
			candidate = fmt.Sprintf("%s-%d", path, n)
		}
		f, err := os.OpenFile(candidate, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			return "", err
		}
		return candidate, f.Close()
	}
}

func enabledPackNames(configDir string, disabled []string) ([]string, error) {
	packsDir := filepath.Join(configDir, PacksDirName)
	entries, err := os.ReadDir(packsDir)
	if err != nil {
		return nil, fmt.Errorf("could not read packs directory %s: %w", packsDir, err)
	}
	var names []string
	for _, entry := range entries {
		name, isPack := packName(entry)
		if isPack && !slices.Contains(disabled, name) {
			names = append(names, name)
		}
	}
	return names, nil
}

func updateDisabled(configDir string, update func([]string) []string) error {
	s := settings.Load(configDir)
	s.DisabledPacks = update(slices.Clone(s.DisabledPacks))
	if len(s.DisabledPacks) == 0 {
		s.DisabledPacks = nil
	}
	if err := settings.Save(configDir, s); err != nil {
		return fmt.Errorf("could not save settings: %w", err)
	}
	return nil
}
