package deck

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chfourie/vimcards/internal/core"
	"github.com/chfourie/vimcards/internal/settings"
)

func oneCardPack(keys string) string {
	return "cards:\n  - mode: normal\n    description: card " + keys + "\n    keys: " + keys + "\n"
}

func disablePacksInSettings(t *testing.T, configDir string, names ...string) {
	t.Helper()
	s := settings.Default()
	s.DisabledPacks = names
	if err := settings.Save(configDir, s); err != nil {
		t.Fatalf("setup: %v", err)
	}
}

func shippedCardCount(t *testing.T, name string) int {
	t.Helper()
	p, err := Shipped(name)
	if err != nil {
		t.Fatalf("shipped %s Pack is invalid: %v", name, err)
	}
	return len(p.Cards)
}

func deckKeys(d core.Deck) []string {
	var keys []string
	for _, c := range d {
		keys = append(keys, c.Keys)
	}
	return keys
}

func mustLoad(t *testing.T, configDir string) Loaded {
	t.Helper()
	loaded, err := Load(configDir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	return loaded
}

func TestLoadListsEveryPackWithItsOriginAndState(t *testing.T) {
	dir := t.TempDir()
	writePack(t, dir, "vim", oneCardPack("w"))
	writePack(t, dir, "mine", oneCardPack("s"))
	writePack(t, dir, "work", "cards:\n  - mode: normal\n    description: a\n    keys: x\n  - mode: normal\n    description: b\n    keys: y\n")
	disablePacksInSettings(t, dir, "work")

	loaded := mustLoad(t, dir)

	want := []PackInfo{
		{Name: "vim", Layer: core.LayerBase, State: PackEnabled, Cards: 1},
		{Name: "lazyvim", Layer: core.LayerShipped, State: PackAvailable, Cards: shippedCardCount(t, "lazyvim")},
		{Name: "mine", Layer: core.LayerOwn, State: PackEnabled, Cards: 1},
		{Name: "work", Layer: core.LayerOwn, State: PackDisabled, Cards: 2},
	}
	if !slices.Equal(loaded.Packs, want) {
		t.Errorf("Packs = %+v, want %+v", loaded.Packs, want)
	}
	if got := deckKeys(loaded.Deck); !slices.Equal(got, []string{"w", "s"}) {
		t.Errorf("Deck keys = %v, want only the enabled Packs' [w s]", got)
	}
}

func TestEnablingAnAvailableShippedPackCopiesTheEmbeddedVersion(t *testing.T) {
	dir := t.TempDir()
	mustLoad(t, dir)

	if err := Enable(dir, "lazyvim"); err != nil {
		t.Fatalf("Enable returned error: %v", err)
	}

	path := PackPath(dir, "lazyvim")
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected the lazyvim Pack file to be written: %v", err)
	}
	embedded, _ := shippedYAML("lazyvim")
	if string(onDisk) != string(embedded) {
		t.Error("the lazyvim Pack file should hold the embedded version")
	}
	loaded := mustLoad(t, dir)
	if i := slices.IndexFunc(loaded.Packs, func(p PackInfo) bool { return p.Name == "lazyvim" }); i < 0 || loaded.Packs[i].State != PackEnabled {
		t.Errorf("lazyvim should be listed as enabled, Packs = %+v", loaded.Packs)
	}

	edited := "hides:\n  - mode: normal\n    keys: s\n"
	writePack(t, dir, "lazyvim", edited)
	if err := Enable(dir, "lazyvim"); err != nil {
		t.Fatalf("second Enable returned error: %v", err)
	}
	if onDisk, _ := os.ReadFile(path); string(onDisk) != edited {
		t.Error("enabling a Pack that already has a file must not overwrite it")
	}
	if slices.Contains(deckKeys(mustLoad(t, dir).Deck), "s") {
		t.Error("only the user's lazyvim file should be read once it exists")
	}
}

func TestDisablingAPackKeepsItsFileAndDropsItsCardsUntilReEnabled(t *testing.T) {
	dir := t.TempDir()
	writePack(t, dir, "vim", oneCardPack("w"))
	minePath := writePack(t, dir, "mine", oneCardPack("s"))
	kept := settings.Default()
	kept.Activity = core.ActivityEndless
	kept.Categories = []string{"motions"}
	if err := settings.Save(dir, kept); err != nil {
		t.Fatalf("setup: %v", err)
	}

	if err := Disable(dir, "mine"); err != nil {
		t.Fatalf("Disable returned error: %v", err)
	}
	if _, err := os.Stat(minePath); err != nil {
		t.Errorf("a disabled Pack's file must stay on disk: %v", err)
	}
	if got := deckKeys(mustLoad(t, dir).Deck); !slices.Equal(got, []string{"w"}) {
		t.Errorf("Deck keys after disabling = %v, want [w]", got)
	}
	s := settings.Load(dir)
	if !slices.Equal(s.DisabledPacks, []string{"mine"}) {
		t.Errorf("settings DisabledPacks = %v, want [mine]", s.DisabledPacks)
	}
	if s.Activity != core.ActivityEndless || !slices.Equal(s.Categories, []string{"motions"}) {
		t.Errorf("disabling a Pack should leave the other settings alone, got %+v", s)
	}

	if err := Enable(dir, "mine"); err != nil {
		t.Fatalf("Enable returned error: %v", err)
	}
	if got := deckKeys(mustLoad(t, dir).Deck); !slices.Equal(got, []string{"w", "s"}) {
		t.Errorf("Deck keys after re-enabling = %v, want [w s]", got)
	}
	if got := settings.Load(dir).DisabledPacks; len(got) != 0 {
		t.Errorf("settings DisabledPacks after re-enabling = %v, want none", got)
	}
}

func TestDisablingTheLastEnabledPackIsRefused(t *testing.T) {
	dir := t.TempDir()
	writePack(t, dir, "vim", oneCardPack("w"))
	writePack(t, dir, "mine", oneCardPack("s"))
	disablePacksInSettings(t, dir, "mine")

	err := Disable(dir, "vim")
	if err == nil {
		t.Fatal("expected disabling the last enabled Pack to be refused")
	}
	if !strings.Contains(err.Error(), "vim") {
		t.Errorf("refusal should name the Pack, got: %v", err)
	}
	if got := settings.Load(dir).DisabledPacks; !slices.Equal(got, []string{"mine"}) {
		t.Errorf("a refused disable must not change settings, DisabledPacks = %v", got)
	}
}

func TestResettingAShippedPackBacksUpTheUsersFileThenRestoresTheEmbeddedVersion(t *testing.T) {
	dir := t.TempDir()
	edited := oneCardPack("w")
	path := writePack(t, dir, "vim", edited)
	now := time.Date(2026, 12, 13, 15, 4, 5, 0, time.UTC)

	backup, err := Reset(dir, "vim", now)
	if err != nil {
		t.Fatalf("Reset returned error: %v", err)
	}

	if filepath.Dir(backup) != filepath.Dir(path) {
		t.Errorf("backup %s should sit beside %s", backup, path)
	}
	if !strings.Contains(filepath.Base(backup), "20261213-150405") {
		t.Errorf("backup name %s should carry the timestamp", backup)
	}
	if saved, err := os.ReadFile(backup); err != nil || string(saved) != edited {
		t.Errorf("backup should hold the user's file verbatim (err=%v)", err)
	}
	embedded, _ := shippedYAML("vim")
	if onDisk, _ := os.ReadFile(path); string(onDisk) != string(embedded) {
		t.Error("the vim Pack file should now hold the embedded version")
	}
	loaded := mustLoad(t, dir)
	if len(loaded.Deck) != shippedCardCount(t, "vim") {
		t.Errorf("Deck has %d cards, want the shipped vim Pack's %d (the backup must not load as a Pack)",
			len(loaded.Deck), shippedCardCount(t, "vim"))
	}
}

func TestResetIsRefusedForAnOwnPack(t *testing.T) {
	dir := t.TempDir()
	writePack(t, dir, "vim", oneCardPack("w"))
	path := writePack(t, dir, "mine", oneCardPack("s"))

	if _, err := Reset(dir, "mine", time.Now()); err == nil {
		t.Fatal("expected Reset of an own Pack to be refused")
	}
	if onDisk, _ := os.ReadFile(path); string(onDisk) != oneCardPack("s") {
		t.Error("a refused reset must leave the file alone")
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 2 {
		t.Errorf("a refused reset must write no backup, packs directory has %d entries", len(entries))
	}
}

func TestFirstRunNoticeSaysOtherPacksAreAvailableAndWhereToFindThem(t *testing.T) {
	loaded := mustLoad(t, filepath.Join(t.TempDir(), "vimcards"))
	for _, want := range []string{"lazyvim", "Packs screen", "p"} {
		if !strings.Contains(loaded.Notice, want) {
			t.Errorf("first-run notice should mention %q, got %q", want, loaded.Notice)
		}
	}
}

func TestMigrationNoticeSaysTheVimPackCanBeResetFromThePacksScreen(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "deck.yaml"), []byte(oneCardPack("gg")), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if notice := mustLoad(t, dir).Notice; !strings.Contains(notice, "reset") || !strings.Contains(notice, "Packs screen") {
		t.Errorf("migration notice should say the Pack can be reset from the Packs screen, got %q", notice)
	}
}

func TestADisabledPackThatDoesNotParseIsListedWithoutFailingTheLoad(t *testing.T) {
	dir := t.TempDir()
	writePack(t, dir, "vim", oneCardPack("w"))
	writePack(t, dir, "broken", "cards: [::")
	disablePacksInSettings(t, dir, "broken")

	loaded := mustLoad(t, dir)
	if !slices.Contains(loaded.Packs, PackInfo{Name: "broken", Layer: core.LayerOwn, State: PackDisabled}) {
		t.Errorf("Packs = %+v, want the broken Pack listed as disabled", loaded.Packs)
	}
	if got := deckKeys(loaded.Deck); !slices.Equal(got, []string{"w"}) {
		t.Errorf("Deck keys = %v, want [w]", got)
	}
}

func TestLoadStillListsThePacksWhenAnEnabledPackIsBroken(t *testing.T) {
	dir := t.TempDir()
	writePack(t, dir, "vim", oneCardPack("w"))
	broken := writePack(t, dir, "mine", "cards: [::")

	loaded, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), broken) {
		t.Fatalf("expected an error naming %s, got %v", broken, err)
	}
	if !slices.Contains(loaded.Packs, PackInfo{Name: "mine", Layer: core.LayerOwn, State: PackEnabled}) {
		t.Errorf("Packs = %+v, want the broken Pack still listed", loaded.Packs)
	}
	if loaded.Deck != nil {
		t.Errorf("no Deck should be assembled while a Pack is broken, got %d cards", len(loaded.Deck))
	}
}

func TestMigrationNoticeReachesTheUserEvenWhenTheMovedDeckFailsToLoad(t *testing.T) {
	dir := t.TempDir()
	twiceDefined := "cards:\n" +
		"  - mode: normal\n    description: First\n    keys: gg\n" +
		"  - mode: normal\n    description: Second\n    keys: gg\n"
	if err := os.WriteFile(filepath.Join(dir, "deck.yaml"), []byte(twiceDefined), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	loaded, err := Load(dir)
	if err == nil {
		t.Fatal("expected the moved deck's clash to fail the load")
	}
	if !strings.Contains(loaded.Notice, "Tiers") || !strings.Contains(loaded.Notice, "Packs screen") {
		t.Errorf("migration notice should survive the failed load, got %q", loaded.Notice)
	}
}

func TestResettingTwiceWithinOneSecondNeverOverwritesTheBackupOfTheUsersCopy(t *testing.T) {
	dir := t.TempDir()
	edited := oneCardPack("w")
	writePack(t, dir, "vim", edited)
	now := time.Date(2026, 12, 13, 15, 4, 5, 0, time.UTC)

	first, err := Reset(dir, "vim", now)
	if err != nil {
		t.Fatalf("first Reset returned error: %v", err)
	}
	second, err := Reset(dir, "vim", now.Add(300*time.Millisecond))
	if err != nil {
		t.Fatalf("second Reset returned error: %v", err)
	}

	if first == second {
		t.Fatalf("both resets backed up to %s", first)
	}
	if saved, err := os.ReadFile(first); err != nil || string(saved) != edited {
		t.Errorf("the first backup should still hold the user's edited file (err=%v)", err)
	}
}
