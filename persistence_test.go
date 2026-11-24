package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicSaveReplacesDataAndCleansTemporaryFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pet.json")
	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := writePetFile(path, []byte(`{"name":"Mochi"}`)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != `{"name":"Mochi"}` {
		t.Fatalf("unexpected saved data %q: %v", data, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("save must remain private: %v, %v", info, err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("temporary save files were left behind: %v", entries)
	}
}

func TestFailedSavePreservesDestinationAndCleansTemporaryFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pet.json")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	previous := filepath.Join(path, "previous-save")
	if err := os.WriteFile(previous, []byte("keep me"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := writePetFile(path, []byte("replacement")); err == nil {
		t.Fatal("expected rename to fail")
	}
	data, err := os.ReadFile(previous)
	if err != nil || string(data) != "keep me" {
		t.Fatalf("previous data changed: %q, %v", data, err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("failed save left temporary files: %v", entries)
	}
}
