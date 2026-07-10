package deck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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

func TestLoadSeedsStarterDeckOnFirstRun(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "vimcards") // does not exist yet

	d, path, seeded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if !seeded {
		t.Error("seeded = false on first run, want true")
	}
	if path != filepath.Join(dir, FileName) {
		t.Errorf("path = %q, want %q", path, filepath.Join(dir, FileName))
	}
	if len(d) == 0 {
		t.Fatal("Load returned an empty deck on first run")
	}

	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected deck file to be written to %s: %v", path, err)
	}
	if string(written) != string(starterYAML) {
		t.Error("written deck file does not match the embedded starter deck")
	}
}

func TestLoadDoesNotOverwriteAnExistingDeck(t *testing.T) {
	dir := t.TempDir()
	custom := "cards:\n  - mode: normal\n    description: My own card\n    keys: gg\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(custom), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	d, _, seeded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if seeded {
		t.Error("seeded = true for an existing deck file, want false")
	}
	if len(d) != 1 || d[0].Description != "My own card" {
		t.Fatalf("Load did not read the existing user deck, got %+v", d)
	}

	// Loading again must still not touch the file.
	if _, _, seeded, err := Load(dir); err != nil || seeded {
		t.Fatalf("second Load: seeded=%v err=%v, want seeded=false err=nil", seeded, err)
	}
	onDisk, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatalf("could not read deck file: %v", err)
	}
	if string(onDisk) != custom {
		t.Error("existing deck file was overwritten")
	}
}

func TestLoadReflectsUserEditsAcrossRuns(t *testing.T) {
	dir := t.TempDir()

	if _, _, _, err := Load(dir); err != nil {
		t.Fatalf("initial seeding Load: %v", err)
	}

	edited := "cards:\n  - mode: insert\n    description: Leave insert mode\n    keys: <Esc>\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(edited), 0o644); err != nil {
		t.Fatalf("simulating a user edit: %v", err)
	}

	d, _, seeded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load after edit returned error: %v", err)
	}
	if seeded {
		t.Error("seeded = true after user had already edited the deck, want false")
	}
	if len(d) != 1 || d[0].Keys != "<Esc>" {
		t.Fatalf("Load did not reflect the user's edit, got %+v", d)
	}
}

func TestLoadRejectsMalformedYAMLWithPathInError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte("cards: [::"), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, _, _, err := Load(dir)
	if err == nil {
		t.Fatal("expected error for malformed YAML, got nil")
	}
	if !strings.Contains(err.Error(), filepath.Join(dir, FileName)) {
		t.Errorf("error should name the deck file path, got: %v", err)
	}
}

func TestLoadRejectsUnknownModeWithOffendingCardNamed(t *testing.T) {
	dir := t.TempDir()
	src := "cards:\n  - mode: normal\n    description: ok\n    keys: k\n  - mode: turbo\n    description: bad\n    keys: b\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, _, _, err := Load(dir)
	if err == nil {
		t.Fatal("expected error for unknown mode, got nil")
	}
	if !strings.Contains(err.Error(), "card 2") || !strings.Contains(err.Error(), "turbo") {
		t.Errorf("error should identify the offending card and mode, got: %v", err)
	}
}

func TestLoadRejectsCardMissingDescriptionOrKeys(t *testing.T) {
	dir := t.TempDir()
	src := "cards:\n  - mode: normal\n    keys: k\n"
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(src), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, _, _, err := Load(dir)
	if err == nil {
		t.Fatal("expected error for missing description, got nil")
	}
	if !strings.Contains(err.Error(), "card 1") || !strings.Contains(err.Error(), "description") {
		t.Errorf("error should identify the offending card and missing field, got: %v", err)
	}
}
