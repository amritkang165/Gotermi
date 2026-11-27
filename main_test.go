package main

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestExitSignalSavesPetWhileWaitingForInput(t *testing.T) {
	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			home := t.TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCLIProcess$")
			cmd.Env = append(os.Environ(), "GOTERMI_TEST_PROCESS=1", "HOME="+home)
			input, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			output, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			if _, err := input.Write([]byte("Mochi\n2\n")); err != nil {
				t.Fatal(err)
			}
			scanner := bufio.NewScanner(output)
			ready := false
			for scanner.Scan() {
				if strings.Contains(scanner.Text(), "ate food") {
					ready = true
					break
				}
			}
			if !ready {
				t.Fatal("CLI did not process action")
			}
			if err := cmd.Process.Signal(sig); err != nil {
				t.Fatal(err)
			}
			for scanner.Scan() {
			}
			if err := cmd.Wait(); err != nil {
				t.Fatalf("signal shutdown failed: %v", err)
			}
			data, err := os.ReadFile(filepath.Join(home, ".gotermi", "pet.json"))
			if err != nil {
				t.Fatal(err)
			}
			var pet Pet
			if err := json.Unmarshal(data, &pet); err != nil {
				t.Fatal(err)
			}
			if pet.Name != "Mochi" || pet.XP < 10 || pet.Hunger < 0 || pet.Hunger > 100 {
				t.Fatalf("shutdown lost the completed action: %+v", pet)
			}
		})
	}
}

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
