package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chfourie/vimcards/internal/deck"
)

const editedVimPack = "cards:\n  - mode: normal\n    description: next word\n    keys: w\n"

// samplePacks opens the Packs screen over a config directory holding an
// edited vim Pack and an own Pack, with the cursor on the vim Pack.
func samplePacks(t *testing.T) (PacksModel, string) {
	t.Helper()
	dir := t.TempDir()
	packsDir := filepath.Join(dir, deck.PacksDirName)
	if err := os.MkdirAll(packsDir, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	for name, content := range map[string]string{
		"vim":  editedVimPack,
		"mine": "cards:\n  - mode: normal\n    description: flash jump\n    keys: s\n",
	} {
		if err := os.WriteFile(filepath.Join(packsDir, name+".yaml"), []byte(content), 0o644); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
	m := NewPacks(dir, SetupModel{})
	m.now = func() time.Time { return time.Date(2026, 12, 13, 15, 4, 5, 0, time.UTC) }
	m.width, m.height = 100, 30
	return m, dir
}

func packFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, deck.PacksDirName))
	if err != nil {
		t.Fatalf("read packs dir: %v", err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func vimPackOnDisk(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(deck.PackPath(dir, "vim"))
	if err != nil {
		t.Fatalf("read vim Pack: %v", err)
	}
	return string(data)
}

func TestResetAsksForConfirmationAndNoLeavesThePackAlone(t *testing.T) {
	m, dir := samplePacks(t)

	out := send(m, "R").(PacksModel)
	if !out.confirmingReset {
		t.Fatal("R on a shipped Pack should ask for confirmation")
	}
	if !strings.Contains(out.View(), "reset") {
		t.Error("the confirmation prompt should be shown")
	}
	if vimPackOnDisk(t, dir) != editedVimPack {
		t.Fatal("R alone must not touch the Pack file")
	}

	out = send(out, "n").(PacksModel)
	if out.confirmingReset {
		t.Error("n should dismiss the confirmation")
	}
	if vimPackOnDisk(t, dir) != editedVimPack || len(packFiles(t, dir)) != 2 {
		t.Errorf("declining must leave the Pack alone and write no backup, files = %v", packFiles(t, dir))
	}
}

func TestEscDismissesTheResetConfirmationWithoutLeavingTheScreen(t *testing.T) {
	m, dir := samplePacks(t)

	got, _ := send(m, "R").Update(key("esc"))
	out, ok := got.(PacksModel)
	if !ok {
		t.Fatalf("esc during the confirmation left the Packs screen (got %T)", got)
	}
	if out.confirmingReset {
		t.Error("esc should dismiss the confirmation")
	}
	if vimPackOnDisk(t, dir) != editedVimPack {
		t.Error("esc must not reset the Pack")
	}
}

func TestResetConfirmedWithYBacksUpThenRestoresTheShippedPack(t *testing.T) {
	m, dir := samplePacks(t)

	out := send(m, "R", "y").(PacksModel)
	if out.confirmingReset {
		t.Error("y should close the confirmation")
	}
	backup := deck.PackPath(dir, "vim") + ".bak-20261213-150405"
	if data, err := os.ReadFile(backup); err != nil || string(data) != editedVimPack {
		t.Errorf("expected the edited Pack backed up to %s (err=%v)", backup, err)
	}
	shipped, err := deck.Shipped("vim")
	if err != nil {
		t.Fatalf("shipped vim Pack: %v", err)
	}
	if len(out.deck) != len(shipped.Cards) {
		t.Errorf("Deck has %d cards after reset, want the shipped vim Pack's %d", len(out.deck), len(shipped.Cards))
	}
	if !strings.Contains(out.View(), filepath.Base(backup)) {
		t.Error("the screen should say where the backup went")
	}
}

func TestResetIsNotOfferedForAnOwnPack(t *testing.T) {
	m, dir := samplePacks(t)

	out := send(m, "G").(PacksModel)
	if out.selected().Name != "mine" {
		t.Fatalf("G should select the last Pack, got %q", out.selected().Name)
	}
	out = send(out, "R").(PacksModel)
	if out.confirmingReset {
		t.Error("R on an own Pack must not ask to reset it")
	}
	if len(packFiles(t, dir)) != 2 {
		t.Errorf("no backup should be written, files = %v", packFiles(t, dir))
	}
}
