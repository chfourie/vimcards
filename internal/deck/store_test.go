package deck

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/chfourie/vimcards/internal/core"
)

func TestConfigDirHonorsXDGConfigHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/xdg-home")
	dir, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir returned error: %v", err)
	}
	if want := filepath.Join("/xdg-home", "vimcards"); dir != want {
		t.Errorf("ConfigDir() = %q, want %q", dir, want)
	}
}

func TestConfigDirFallsBackToDotConfig(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir returned error: %v", err)
	}
	if want := filepath.Join(home, ".config", "vimcards"); dir != want {
		t.Errorf("ConfigDir() = %q, want %q", dir, want)
	}
}

func writePack(t *testing.T, configDir, name, content string) string {
	t.Helper()
	dir := filepath.Join(configDir, PacksDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	path := filepath.Join(dir, name+".yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	return path
}

func TestLoadSeedsTheVimPackOnFirstRun(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "vimcards") // does not exist yet

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	packsDir := filepath.Join(dir, "packs")
	if loaded.PacksDir != packsDir {
		t.Errorf("PacksDir = %q, want %q", loaded.PacksDir, packsDir)
	}
	shipped, err := Shipped("vim")
	if err != nil {
		t.Fatalf("shipped vim Pack is invalid: %v", err)
	}
	if len(loaded.Deck) != len(shipped.Cards) {
		t.Errorf("Deck has %d cards, want the shipped vim Pack's %d", len(loaded.Deck), len(shipped.Cards))
	}
	wantPacks := []PackInfo{
		{Name: "vim", Layer: core.LayerBase, State: PackEnabled, Cards: len(shipped.Cards)},
		{Name: "lazyvim", Layer: core.LayerShipped, State: PackAvailable, Cards: shippedCardCount(t, "lazyvim")},
	}
	if !slices.Equal(loaded.Packs, wantPacks) {
		t.Errorf("Packs = %+v, want %+v", loaded.Packs, wantPacks)
	}
	if !strings.Contains(loaded.Notice, packsDir) {
		t.Errorf("first-run notice should say where the Packs live, got %q", loaded.Notice)
	}

	seeded, err := os.ReadFile(filepath.Join(packsDir, "vim.yaml"))
	if err != nil {
		t.Fatalf("expected the vim Pack file to be written: %v", err)
	}
	reparsed, err := core.ParsePack("vim", core.LayerBase, seeded)
	if err != nil || len(reparsed.Cards) != len(shipped.Cards) {
		t.Errorf("seeded vim Pack file does not hold the shipped vim Pack (err=%v)", err)
	}
}

func TestLoadReadsTheUsersEditedVimPackWithoutReseeding(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir); err != nil {
		t.Fatalf("initial seeding Load: %v", err)
	}

	edited := "cards:\n  - mode: insert\n    description: Leave insert mode\n    keys: <Esc>\n"
	path := writePack(t, dir, "vim", edited)

	for run := 1; run <= 2; run++ {
		loaded, err := Load(dir)
		if err != nil {
			t.Fatalf("Load %d after edit returned error: %v", run, err)
		}
		if len(loaded.Deck) != 1 || loaded.Deck[0].Keys != "<Esc>" {
			t.Fatalf("Load %d did not reflect the user's edit, got %d cards", run, len(loaded.Deck))
		}
		if loaded.Notice != "" {
			t.Errorf("Load %d gave notice %q, want none once the Packs exist", run, loaded.Notice)
		}
	}
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("could not read the vim Pack file: %v", err)
	}
	if string(onDisk) != edited {
		t.Error("the user's vim Pack file was overwritten")
	}
}

func TestLoadMovesALegacyDeckFileToBecomeTheVimPack(t *testing.T) {
	dir := t.TempDir()
	legacy := "cards:\n  - mode: normal\n    description: My own card\n    keys: gg\n"
	legacyPath := filepath.Join(dir, "deck.yaml")
	if err := os.WriteFile(legacyPath, []byte(legacy), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(loaded.Deck) != 1 || loaded.Deck[0].Description != "My own card" || loaded.Deck[0].Pack != "vim" {
		t.Errorf("Deck has %d cards, want the legacy deck's one card, from the vim Pack", len(loaded.Deck))
	}
	wantPacks := []PackInfo{
		{Name: "vim", Layer: core.LayerBase, State: PackEnabled, Cards: 1},
		{Name: "lazyvim", Layer: core.LayerShipped, State: PackAvailable, Cards: shippedCardCount(t, "lazyvim")},
	}
	if !slices.Equal(loaded.Packs, wantPacks) {
		t.Errorf("Packs = %+v, want %+v", loaded.Packs, wantPacks)
	}
	moved, err := os.ReadFile(filepath.Join(dir, "packs", "vim.yaml"))
	if err != nil || string(moved) != legacy {
		t.Errorf("vim Pack file should hold the legacy deck verbatim (err=%v)", err)
	}
	if _, err := os.Stat(legacyPath); !os.IsNotExist(err) {
		t.Errorf("legacy deck file should be gone after the move, stat err = %v", err)
	}
	if !strings.Contains(loaded.Notice, "Tiers") || !strings.Contains(loaded.Notice, filepath.Join(dir, "packs", "vim.yaml")) {
		t.Errorf("migration notice should name the new file and say it carries no Tiers, got %q", loaded.Notice)
	}

	again, err := Load(dir)
	if err != nil {
		t.Fatalf("second Load returned error: %v", err)
	}
	if again.Notice != "" {
		t.Errorf("migration notice should appear once, second Load gave %q", again.Notice)
	}
}

func TestLoadIgnoresALegacyDeckFileOnceThePacksDirectoryExists(t *testing.T) {
	dir := t.TempDir()
	writePack(t, dir, "vim", "cards:\n  - mode: normal\n    description: Pack card\n    keys: w\n")
	legacy := "cards:\n  - mode: normal\n    description: Legacy card\n    keys: gg\n"
	legacyPath := filepath.Join(dir, "deck.yaml")
	if err := os.WriteFile(legacyPath, []byte(legacy), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(loaded.Deck) != 1 || loaded.Deck[0].Description != "Pack card" {
		t.Errorf("Deck should hold only the vim Pack's card, got %d cards", len(loaded.Deck))
	}
	if loaded.Notice != "" {
		t.Errorf("notice = %q, want none", loaded.Notice)
	}
	if onDisk, err := os.ReadFile(legacyPath); err != nil || string(onDisk) != legacy {
		t.Errorf("legacy deck file should be left untouched (err=%v)", err)
	}
}

func TestLoadLayersAHandWrittenPackOverTheVimPack(t *testing.T) {
	dir := t.TempDir()
	writePack(t, dir, "vim", `
cards:
  - mode: normal
    description: Substitute a character
    keys: s
  - mode: normal
    description: Rename symbol
    keys: grn
  - mode: normal
    description: Next word
    keys: w
    tier: essential
`)
	writePack(t, dir, "mine", `
hides:
  - mode: normal
    keys: grn
cards:
  - mode: normal
    description: Flash jump
    keys: s
`)

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	type dealtCard struct {
		pack, keys, description string
		tier                    core.Tier
	}
	var got []dealtCard
	for _, c := range loaded.Deck {
		got = append(got, dealtCard{c.Pack, c.Keys, c.Description, c.Tier})
	}
	want := []dealtCard{
		{"vim", "w", "Next word", core.TierEssential},
		{"mine", "s", "Flash jump", core.TierUseful},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Deck = %+v, want %+v", got, want)
	}

	wantPacks := []PackInfo{
		{Name: "vim", Layer: core.LayerBase, State: PackEnabled, Cards: 3},
		{Name: "lazyvim", Layer: core.LayerShipped, State: PackAvailable, Cards: shippedCardCount(t, "lazyvim")},
		{Name: "mine", Layer: core.LayerOwn, State: PackEnabled, Cards: 1},
	}
	if !slices.Equal(loaded.Packs, wantPacks) {
		t.Errorf("Packs = %+v, want %+v", loaded.Packs, wantPacks)
	}
}

func TestLoadListsOwnPacksByNameAndIgnoresFilesThatAreNotPacks(t *testing.T) {
	dir := t.TempDir()
	oneCard := func(keys string) string {
		return "cards:\n  - mode: normal\n    description: d\n    keys: " + keys + "\n"
	}
	writePack(t, dir, "zed", oneCard("z"))
	writePack(t, dir, "vim", oneCard("v"))
	writePack(t, dir, "alpha", oneCard("a"))
	packsDir := filepath.Join(dir, "packs")
	for name, content := range map[string]string{
		"vim.yaml.bak": "cards: [::",
		"notes.txt":    "not a Pack",
		".yaml":        "cards: [::",
	} {
		if err := os.WriteFile(filepath.Join(packsDir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
	if err := os.Mkdir(filepath.Join(packsDir, "folder.yaml"), 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	wantPacks := []PackInfo{
		{Name: "vim", Layer: core.LayerBase, State: PackEnabled, Cards: 1},
		{Name: "lazyvim", Layer: core.LayerShipped, State: PackAvailable, Cards: shippedCardCount(t, "lazyvim")},
		{Name: "alpha", Layer: core.LayerOwn, State: PackEnabled, Cards: 1},
		{Name: "zed", Layer: core.LayerOwn, State: PackEnabled, Cards: 1},
	}
	if !slices.Equal(loaded.Packs, wantPacks) {
		t.Errorf("Packs = %+v, want %+v", loaded.Packs, wantPacks)
	}
}

func TestLoadRejectsAMalformedPackWithItsPathInTheError(t *testing.T) {
	cases := map[string]struct {
		content string
		want    []string
	}{
		"malformed YAML":      {"cards: [::", nil},
		"unknown mode":        {"cards:\n  - mode: normal\n    description: ok\n    keys: k\n  - mode: turbo\n    description: bad\n    keys: b\n", []string{"card 2", "turbo"}},
		"missing description": {"cards:\n  - mode: normal\n    keys: k\n", []string{"card 1", "description"}},
		"unknown tier":        {"cards:\n  - mode: normal\n    description: d\n    keys: k\n    tier: vital\n", []string{"card 1", "vital"}},
		"malformed hide":      {"hides:\n  - mode: normal\n", []string{"hide 1", "keys"}},
	}
	for name, c := range cases {
		dir := t.TempDir()
		writePack(t, dir, "vim", "cards:\n  - mode: normal\n    description: fine\n    keys: w\n")
		broken := writePack(t, dir, "mine", c.content)

		_, err := Load(dir)
		if err == nil {
			t.Errorf("%s: expected error, got nil", name)
			continue
		}
		for _, want := range append(c.want, broken) {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: error should contain %q, got: %v", name, want, err)
			}
		}
	}
}

func TestLoadRejectsASameLayerClashNamingBothPacks(t *testing.T) {
	dir := t.TempDir()
	writePack(t, dir, "vim", "cards:\n  - mode: normal\n    description: fine\n    keys: w\n")
	writePack(t, dir, "home", "cards:\n  - mode: normal\n    description: home\n    keys: gd\n")
	writePack(t, dir, "work", "cards:\n  - mode: normal\n    description: work\n    keys: gd\n")

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected a same-layer clash error, got nil")
	}
	for _, want := range []string{"home", "work", "normal", "gd", filepath.Join(dir, "packs")} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should contain %q, got: %v", want, err)
		}
	}
}

func TestLoadRejectsAPacksDirectoryWithNoCards(t *testing.T) {
	dir := t.TempDir()
	packsDir := filepath.Join(dir, "packs")
	if err := os.MkdirAll(packsDir, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected an error for an empty packs directory, got nil")
	}
	if !strings.Contains(err.Error(), packsDir) {
		t.Errorf("error should name the packs directory, got: %v", err)
	}
	if entries, _ := os.ReadDir(packsDir); len(entries) != 0 {
		t.Error("an existing packs directory must not be re-seeded")
	}
}
