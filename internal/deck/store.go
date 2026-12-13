package deck

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/chfourie/vimcards/internal/core"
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

// PackInfo describes one Pack that contributes to the Deck. Cards counts the
// cards in the Pack's file, including any a higher layer replaces or hides.
type PackInfo struct {
	Name  string
	Layer core.Layer
	Cards int
}

// Loaded is what Load found in the config directory. Packs are in assembly
// order: by layer, then by name. Notice is a one-time message for the user
// about what this call changed on disk, empty when it changed nothing.
type Loaded struct {
	Deck     core.Deck
	Packs    []PackInfo
	PacksDir string
	Notice   string
}

// Load assembles the Deck from every Pack file in configDir's packs
// directory. On first run it seeds the vim Pack, or moves a legacy deck file
// in to become the vim Pack. An existing Pack file is never overwritten:
// every call reads exactly what is on disk, so user edits are what gets
// drilled. An error from a malformed Pack carries its file path, so the
// message points the user at the file to fix.
func Load(configDir string) (Loaded, error) {
	packsDir := filepath.Join(configDir, PacksDirName)

	notice, err := ensurePacksDir(configDir, packsDir)
	if err != nil {
		return Loaded{}, err
	}
	packs, err := readPacks(packsDir)
	if err != nil {
		return Loaded{}, err
	}
	d, err := core.Assemble(packs)
	if err != nil {
		return Loaded{}, fmt.Errorf("%s: %w", packsDir, err)
	}

	infos := make([]PackInfo, len(packs))
	for i, p := range packs {
		infos[i] = PackInfo{Name: p.Name, Layer: p.Layer, Cards: len(p.Cards)}
	}
	return Loaded{Deck: d, Packs: infos, PacksDir: packsDir, Notice: notice}, nil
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
		return fmt.Sprintf("moved your deck file to %s: it is now your %s Pack. Its cards carry no Tiers, so each counts as useful",
			vimPath, basePackName), nil
	}

	vimYAML, _ := shippedYAML(basePackName)
	if err := os.WriteFile(vimPath, vimYAML, 0o644); err != nil {
		os.Remove(vimPath)
		os.Remove(packsDir)
		return "", fmt.Errorf("could not write the %s Pack to %s: %w", basePackName, vimPath, err)
	}
	return fmt.Sprintf("created your %s Pack in %s", basePackName, packsDir), nil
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

func readPacks(packsDir string) ([]core.Pack, error) {
	entries, err := os.ReadDir(packsDir)
	if err != nil {
		return nil, fmt.Errorf("could not read packs directory %s: %w", packsDir, err)
	}

	var packs []core.Pack
	for _, entry := range entries {
		name, isPackFile := strings.CutSuffix(entry.Name(), packFileExt)
		if !isPackFile || name == "" || entry.IsDir() {
			continue
		}
		path := filepath.Join(packsDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("could not read Pack file %s: %w", path, err)
		}
		pack, err := core.ParsePack(name, layerOf(name), data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		packs = append(packs, pack)
	}
	slices.SortFunc(packs, core.ComparePacks)
	return packs, nil
}
