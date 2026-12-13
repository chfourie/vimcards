package deck

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/chfourie/vimcards/internal/core"
	"github.com/chfourie/vimcards/internal/settings"
)

// PacksDirName is the directory within the config directory holding one
// YAML file per Pack, each named after its Pack.
const PacksDirName = "packs"

const packFileExt = ".yaml"

// legacyDeckFileName is the single deck file vimcards used before Packs.
const legacyDeckFileName = "deck.yaml"

// ConfigDir returns the vimcards config directory following XDG Base
// Directory conventions: $XDG_CONFIG_HOME/vimcards if $XDG_CONFIG_HOME is
// set, otherwise ~/.config/vimcards. Both frontends resolve the Packs
// through this same path, so the TUI and the web frontend always share one
// Deck.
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

// PackState is whether a Pack contributes to the Deck.
type PackState string

const (
	// PackEnabled is a Pack whose file exists and is not disabled.
	PackEnabled PackState = "enabled"
	// PackDisabled is a Pack whose file is kept on disk but contributes
	// nothing to the Deck.
	PackDisabled PackState = "disabled"
	// PackAvailable is a shipped Pack with no file in the packs directory
	// yet; enabling it copies the embedded version there.
	PackAvailable PackState = "available"
)

// PackInfo describes one Pack, shipped or the user's own. Cards counts the
// cards in the Pack's file (the embedded version for an available Pack),
// including any a higher layer replaces or hides.
type PackInfo struct {
	Name  string
	Layer core.Layer
	State PackState
	Cards int
}

// Loaded is what Load found in the config directory. Packs lists every Pack
// in assembly order: by layer, then by name. Notice is a one-time message for
// the user about what this call changed on disk, empty when it changed
// nothing.
type Loaded struct {
	Deck     core.Deck
	Packs    []PackInfo
	PacksDir string
	Notice   string
}

// Load assembles the Deck from every enabled Pack file in configDir's packs
// directory; the Packs disabled in settings are listed but left out. On
// first run it seeds the vim Pack, or moves a legacy deck file in to become
// the vim Pack. An existing Pack file is never overwritten: every call reads
// exactly what is on disk, so user edits are what gets drilled. An error from
// a malformed Pack carries its file path, so the message points the user at
// the file to fix. Even with an error, Packs and PacksDir are filled in when
// the packs directory could be read, so the Packs screen can still list them,
// and Notice is filled in, so a one-time notice is never lost.
func Load(configDir string) (Loaded, error) {
	packsDir := filepath.Join(configDir, PacksDirName)

	notice, err := ensurePacksDir(configDir, packsDir)
	if err != nil {
		return Loaded{}, err
	}
	disabled := settings.Load(configDir).DisabledPacks
	onDisk, readErr := readPacks(packsDir, disabled)
	if onDisk == nil && readErr != nil {
		return Loaded{Notice: notice}, readErr
	}

	var enabled []core.Pack
	var infos []PackInfo
	for _, p := range onDisk {
		state := PackEnabled
		if slices.Contains(disabled, p.Name) {
			state = PackDisabled
		} else {
			enabled = append(enabled, p)
		}
		infos = append(infos, PackInfo{Name: p.Name, Layer: p.Layer, State: state, Cards: len(p.Cards)})
	}
	for _, name := range ShippedNames() {
		if slices.ContainsFunc(onDisk, func(p core.Pack) bool { return p.Name == name }) {
			continue
		}
		shipped, err := Shipped(name)
		if err != nil {
			return Loaded{Notice: notice}, err
		}
		infos = append(infos, PackInfo{Name: name, Layer: shipped.Layer, State: PackAvailable, Cards: len(shipped.Cards)})
	}
	slices.SortStableFunc(infos, func(a, b PackInfo) int {
		return core.ComparePacks(core.Pack{Name: a.Name, Layer: a.Layer}, core.Pack{Name: b.Name, Layer: b.Layer})
	})

	listed := Loaded{Packs: infos, PacksDir: packsDir, Notice: notice}
	if readErr != nil {
		return listed, readErr
	}
	d, err := core.Assemble(enabled)
	if err != nil {
		return listed, fmt.Errorf("%s: %w", packsDir, err)
	}
	listed.Deck = d
	return listed, nil
}

func packPath(packsDir, name string) string {
	return filepath.Join(packsDir, name+packFileExt)
}

// ensurePacksDir creates the packs directory when it is missing, filling it
// with the user's legacy deck file if they have one and the shipped vim Pack
// otherwise. Once the directory exists it is left alone, legacy file or not.
func ensurePacksDir(configDir, packsDir string) (notice string, err error) {
	if exists, err := pathExists(packsDir); err != nil || exists {
		return "", err
	}
	legacyPath := filepath.Join(configDir, legacyDeckFileName)
	hasLegacyDeck, err := pathExists(legacyPath)
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(packsDir, 0o755); err != nil {
		return "", fmt.Errorf("could not create packs directory %s: %w", packsDir, err)
	}
	vimPath := packPath(packsDir, basePackName)
	if hasLegacyDeck {
		if err := os.Rename(legacyPath, vimPath); err != nil {
			os.Remove(packsDir)
			return "", fmt.Errorf("could not move %s to %s: %w", legacyPath, vimPath, err)
		}
		return fmt.Sprintf("moved your deck file to %s: it is now your %s Pack. Its cards carry no Tiers, so each counts as useful; "+
			"reset it from the Packs screen (press p in the setup menu) to pick them up",
			vimPath, basePackName), nil
	}

	vimYAML, _ := shippedYAML(basePackName)
	if err := os.WriteFile(vimPath, vimYAML, 0o644); err != nil {
		os.Remove(vimPath)
		os.Remove(packsDir)
		return "", fmt.Errorf("could not write the %s Pack to %s: %w", basePackName, vimPath, err)
	}
	notice = fmt.Sprintf("created your %s Pack in %s", basePackName, packsDir)
	if others := slices.DeleteFunc(ShippedNames(), func(n string) bool { return n == basePackName }); len(others) > 0 {
		notice += fmt.Sprintf(". Other Packs are available (%s): press p in the setup menu to open the Packs screen",
			strings.Join(others, ", "))
	}
	return notice, nil
}

// packName is the name of the Pack a packs directory entry holds; only
// regular files ending in the Pack file extension are Packs.
func packName(entry os.DirEntry) (string, bool) {
	name, isPackFile := strings.CutSuffix(entry.Name(), packFileExt)
	return name, isPackFile && name != "" && !entry.IsDir()
}

func pathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	default:
		return false, fmt.Errorf("could not access %s: %w", path, err)
	}
}

// readPacks parses every Pack file in packsDir. A Pack that cannot be read or
// parsed is returned with no cards so it can still be listed; for an enabled
// Pack the first such failure is also returned as the error. A disabled Pack
// that does not parse is no error, so a Pack broken in the editor can be
// switched off while it is fixed. The packs slice is nil only when the
// directory itself cannot be read.
func readPacks(packsDir string, disabled []string) ([]core.Pack, error) {
	entries, err := os.ReadDir(packsDir)
	if err != nil {
		return nil, fmt.Errorf("could not read packs directory %s: %w", packsDir, err)
	}

	packs := []core.Pack{}
	var firstErr error
	for _, entry := range entries {
		name, isPack := packName(entry)
		if !isPack {
			continue
		}
		pack, err := readPack(filepath.Join(packsDir, entry.Name()), name)
		if err != nil {
			pack = core.Pack{Name: name, Layer: layerOf(name)}
			if firstErr == nil && !slices.Contains(disabled, name) {
				firstErr = err
			}
		}
		packs = append(packs, pack)
	}
	slices.SortFunc(packs, core.ComparePacks)
	return packs, firstErr
}

func readPack(path, name string) (core.Pack, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return core.Pack{}, fmt.Errorf("could not read Pack file %s: %w", path, err)
	}
	pack, err := core.ParsePack(name, layerOf(name), data)
	if err != nil {
		return core.Pack{}, fmt.Errorf("%s: %w", path, err)
	}
	return pack, nil
}
