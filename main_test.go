package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLIProcess(t *testing.T) {
	if os.Getenv("GOTERMI_TEST_PROCESS") == "1" {
		main()
		os.Exit(0)
	}
}

func runCLI(t *testing.T, home, input string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCLIProcess$")
	cmd.Env = append(os.Environ(), "GOTERMI_TEST_PROCESS=1", "HOME="+home)
	cmd.Stdin = strings.NewReader(input)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("CLI failed: %v\n%s", err, output)
	}
	return string(output)
}

func TestPipedInputKeepsPetNameAndMenuActions(t *testing.T) {
	home := t.TempDir()
	output := runCLI(t, home, "Mochi\ninvalid\n2 3\n1\n5\n")
	if strings.Count(output, "Invalid choice.") != 2 {
		t.Fatalf("expected two rejected lines, got %s", output)
	}
	data, err := os.ReadFile(filepath.Join(home, ".gotermi", "pet.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pet Pet
	if err := json.Unmarshal(data, &pet); err != nil {
		t.Fatal(err)
	}
	if pet.Name != "Mochi" || pet.XP != 0 {
		t.Fatalf("input was lost or invalid input triggered an action: %+v", pet)
	}
}

func TestCLIStopsAtEOFAndAcceptsFinalLineWithoutNewline(t *testing.T) {
	for _, input := range []string{"Mochi\n", "Mochi\n5"} {
		output := runCLI(t, t.TempDir(), input)
		if strings.Count(output, "Enter choice:") != 1 {
			t.Fatalf("expected one prompt before exit, got %s", output)
		}
	}
}
