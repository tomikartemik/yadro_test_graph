package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"impulse/graph-engine/internal/config"
)

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	err := os.WriteFile(path, []byte(`{"Floors":3,"Monsters":4,"OpenAt":"10:00:00","Duration":5}`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	got, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if got.Floors != 3 || got.Monsters != 4 || got.OpenAt != "10:00:00" || got.Duration != 5 {
		t.Fatalf("unexpected config: %+v", got)
	}
}

func TestLoadConfigRejectsInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	err := os.WriteFile(path, []byte(`{bad json}`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := config.Load(path); err == nil {
		t.Fatal("expected error")
	}
}
