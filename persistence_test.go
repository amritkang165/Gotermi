package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidSavesArePreservedWithoutCreatingAnotherPet(t *testing.T) {
	for _, original := range []string{`{"name":`, `null`, `[]`} {
		t.Run(original, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			path, err := getSaveFilePath()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			reader := bufio.NewReader(strings.NewReader("Replacement\n"))
			if _, err := loadPet(reader); err == nil {
				t.Fatal("invalid save was accepted")
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != original {
				t.Fatalf("save was overwritten: %q, %v", data, err)
			}
			name, _ := reader.ReadString('\n')
			if name != "Replacement\n" {
				t.Fatal("load failure prompted for a new pet")
			}
		})
	}
}

func TestSaveDirectoryFailureDoesNotFallBackToWorkingDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, ".gotermi"), []byte("blocked"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadPet(bufio.NewReader(strings.NewReader("Mochi\n"))); err == nil {
		t.Fatal("expected save directory error")
	}
}

func TestEmptyInputDoesNotCreateAPet(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, err := loadPet(bufio.NewReader(strings.NewReader(""))); err == nil {
		t.Fatal("expected input error")
	}
	path, err := getSaveFilePath()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("unexpected save: %v", err)
	}
}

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
