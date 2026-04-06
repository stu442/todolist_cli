package storage

import (
	"os"
	"path/filepath"
	"testing"

	"test-todo/internal/todo"
)

func TestSettingsLoadDefaultsWhenFileMissing(t *testing.T) {
	repo := NewSettingsRepository(filepath.Join(t.TempDir(), todo.SettingsFileName))

	settings, err := repo.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if !settings.ShowGuide {
		t.Fatal("expected missing settings file to default showGuide=true")
	}
}

func TestSettingsSaveCreatesFileAndRoundTripsShowGuide(t *testing.T) {
	repo := NewSettingsRepository(filepath.Join(t.TempDir(), todo.SettingsFileName))

	if err := repo.Save(Settings{ShowGuide: false}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if _, err := os.Stat(repo.Path()); err != nil {
		t.Fatalf("expected settings file to be created, got %v", err)
	}

	settings, err := repo.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if settings.ShowGuide {
		t.Fatal("expected showGuide=false after round trip")
	}
}

func TestSettingsLoadRejectsInvalidJSON(t *testing.T) {
	repo := NewSettingsRepository(filepath.Join(t.TempDir(), todo.SettingsFileName))
	if err := os.WriteFile(repo.Path(), []byte("{invalid"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	settings, err := repo.Load()
	if err == nil {
		t.Fatal("expected Load to fail for invalid settings JSON")
	}
	if !settings.ShowGuide {
		t.Fatal("expected invalid settings load to fall back to default showGuide=true")
	}
}

func TestSettingsSaveFailsWhenTargetIsDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), todo.SettingsFileName)
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatalf("Mkdir returned error: %v", err)
	}

	repo := NewSettingsRepository(path)
	if err := repo.Save(Settings{ShowGuide: false}); err == nil {
		t.Fatal("expected Save to fail when settings path is a directory")
	}
}
