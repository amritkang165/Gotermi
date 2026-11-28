package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	Bold   = "\033[1m"
)

type Pet struct {
	Name      string `json:"name"`
	Hunger    int    `json:"hunger"`
	Happiness int    `json:"happiness"`
	Energy    int    `json:"energy"`
	Level     int    `json:"level"`
	XP        int    `json:"xp"`
}

func getSaveFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locate home directory: %w", err)
	}

	folderPath := filepath.Join(homeDir, ".gotermi")

	err = os.MkdirAll(folderPath, 0700)
	if err != nil {
		return "", fmt.Errorf("open save directory: %w", err)
	}

	return filepath.Join(folderPath, "pet.json"), nil
}

func fixStats(pet *Pet) {
	if pet.Hunger < 0 {
		pet.Hunger = 0
	}
	if pet.Hunger > 100 {
		pet.Hunger = 100
	}

	if pet.Happiness < 0 {
		pet.Happiness = 0
	}
	if pet.Happiness > 100 {
		pet.Happiness = 100
	}

	if pet.Energy < 0 {
		pet.Energy = 0
	}
	if pet.Energy > 100 {
		pet.Energy = 100
	}

	if pet.Level <= 0 {
		pet.Level = 1
	}

	if pet.XP < 0 {
		pet.XP = 0
	}
	if pet.XP >= 100 {
		pet.Level += pet.XP / 100
		pet.XP %= 100
	}
}

func addXP(pet *Pet, amount int) {
	pet.XP += amount

	for pet.XP >= 100 {
		pet.Level++
		pet.XP -= 100
		fmt.Println(Green + "🎉 Level up! " + pet.Name + " is now level " + fmt.Sprint(pet.Level) + "!" + Reset)
	}
}

func savePet(pet Pet) error {
	data, err := json.MarshalIndent(pet, "", "  ")
	if err != nil {
		return err
	}
	path, err := getSaveFilePath()
	if err != nil {
		return err
	}
	return writePetFile(path, data)
}

// Write alongside the destination so a failed or interrupted save leaves the
// previous file intact. Rename publishes the complete file in one operation.
func writePetFile(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".pet-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func saveAndReport(pet Pet) bool {
	if err := savePet(pet); err != nil {
		fmt.Println(Red+"Error saving pet:"+Reset, err)
		return false
	}
	return true
}

func createNewPet(reader *bufio.Reader) (Pet, error) {
	fmt.Print(Cyan + "Name your pet: " + Reset)
	name, err := reader.ReadString('\n')
	if err != nil && (err != io.EOF || strings.TrimSpace(name) == "") {
		return Pet{}, fmt.Errorf("read pet name: %w", err)
	}
	name = strings.TrimSpace(name)

	if name == "" {
		name = "Chunari"
	}

	pet := Pet{
		Name:      name,
		Hunger:    50,
		Happiness: 70,
		Energy:    80,
		Level:     1,
		XP:        0,
	}

	if err := savePet(pet); err != nil {
		return Pet{}, fmt.Errorf("create pet save: %w", err)
	}
	fmt.Println(Green + "New pet created successfully 🐹" + Reset)

	return pet, nil
}

func loadPet(reader *bufio.Reader) (Pet, error) {
	path, err := getSaveFilePath()
	if err != nil {
		return Pet{}, err
	}
	data, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		fmt.Println(Yellow + "No saved pet found. Let's create one." + Reset)
		return createNewPet(reader)
	}
	if err != nil {
		return Pet{}, fmt.Errorf("read save %s (left unchanged): %w", path, err)
	}

	var pet *Pet

	err = json.Unmarshal(data, &pet)
	if err != nil || pet == nil {
		return Pet{}, fmt.Errorf("invalid save %s; restore or move this file before starting a new pet", path)
	}

	if pet.Name == "" {
		pet.Name = "Chunari"
	}

	if pet.Level <= 0 {
		pet.Level = 1
	}

	fixStats(pet)

	fmt.Println(Green + "Loaded saved pet 💾" + Reset)
	return *pet, nil
}

type inputLine struct {
	text string
	err  error
}

// Only input runs in the background. Pet mutations and saves stay on the main
// goroutine, including shutdown after an interrupt during an action.
func readLines(reader *bufio.Reader, done <-chan struct{}) <-chan inputLine {
	lines := make(chan inputLine)
	go func() {
		defer close(lines)
		for {
			line, err := reader.ReadString('\n')
			select {
			case lines <- inputLine{line, err}:
			case <-done:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	return lines
}

func getMoodFace(pet Pet) string {
	if pet.Hunger >= 80 {
		return `
        /\_/\
       ( T.T )
        > ^ <
`
	} else if pet.Energy <= 20 {
		return `
        /\_/\
       ( -.- ) zZ
        > ^ <
`
	} else if pet.Happiness >= 85 {
		return `
        /\_/\
       ( ^.^ )
        > ^ <
`
	} else if pet.Happiness <= 30 {
		return `
        /\_/\
       ( ;_; )
        > ^ <
`
	} else {
		return `
        /\_/\
       ( o.o )
        > ^ <
`
	}
}

func showAsciiPet(pet Pet) {
	fmt.Println(Purple + getMoodFace(pet) + Reset)

	fmt.Println(Cyan + "   ─────────────" + Reset)
	fmt.Println(Bold + "      " + strings.ToUpper(pet.Name) + "🌸" + Reset)
	fmt.Println(Cyan + "   🌸🌸🌸" + Reset)
	fmt.Println(Cyan + "   ─────────────" + Reset)
}

func makeBar(value int) string {
	totalBars := 5
	filledBars := value / 20
	emptyBars := totalBars - filledBars

	bar := ""

	for i := 0; i < filledBars; i++ {
		bar += "●"
	}

	for i := 0; i < emptyBars; i++ {
		bar += "○"
	}

	return bar
}

func showStatus(pet Pet) {
	fmt.Println(Cyan + "\n╭────────────────────╮" + Reset)
	fmt.Println(Bold + "  " + pet.Name + " 🌸" + Reset)
	fmt.Println(Cyan + "  ├────────────────────┤" + Reset)

	fmt.Println(Purple+"  Level     "+Reset, pet.Level)
	fmt.Println(Purple+"  XP        "+Reset, makeBar(pet.XP), fmt.Sprintf("%d%%", pet.XP))
	fmt.Println(Yellow+"  Hunger    "+Reset, makeBar(pet.Hunger), fmt.Sprintf("%d%%", pet.Hunger))
	fmt.Println(Green+"  Happy     "+Reset, makeBar(pet.Happiness), fmt.Sprintf("%d%%", pet.Happiness))
	fmt.Println(Blue+"  Energy    "+Reset, makeBar(pet.Energy), fmt.Sprintf("%d%%", pet.Energy))

	fmt.Println(Cyan + "  ├────────────────────┤" + Reset)
	fmt.Println("  Keep me alive! 🐹")
	fmt.Println(Cyan + "╰────────────────────╯" + Reset)
}

func feedPet(pet *Pet) {
	pet.Hunger -= 10
	pet.Happiness += 5
	addXP(pet, 10)

	fmt.Println(Green + pet.Name + " ate food 😋" + Reset)
}

func playWithPet(pet *Pet) {
	pet.Happiness += 10
	pet.Energy -= 5
	pet.Hunger += 5
	addXP(pet, 15)

	fmt.Println(Purple + pet.Name + " played with you 🥰 🐾" + Reset)
}

func sleepPet(pet *Pet) {
	pet.Energy += 20
	pet.Hunger += 5
	addXP(pet, 8)

	fmt.Println(Blue + pet.Name + " took a nap 😴" + Reset)
}

func checkMood(pet Pet) {
	if pet.Hunger >= 80 {
		fmt.Println(Red + pet.Name + " is starving 😭 Feed the poor thing." + Reset)
	} else if pet.Energy <= 20 {
		fmt.Println(Blue + pet.Name + " is exhausted 😴 Let it sleep." + Reset)
	} else if pet.Happiness >= 85 {
		fmt.Println(Green + pet.Name + " is super happy 🥳" + Reset)
	} else if pet.Happiness <= 30 {
		fmt.Println(Yellow + pet.Name + " is sad 😔 Play with it." + Reset)
	} else {
		fmt.Println(Cyan + pet.Name + " is chilling 🐹" + Reset)
	}
}

func randomEvent(pet *Pet) {
	event := rand.Intn(5)

	if event == 0 {
		fmt.Println(Green+"Random event:"+Reset, pet.Name, "found a cookie 🍪")
		pet.Happiness += 5
		addXP(pet, 5)
	} else if event == 1 {
		fmt.Println(Yellow+"Random event:"+Reset, pet.Name, "got bored 😭")
		pet.Happiness -= 5
	} else if event == 2 {
		fmt.Println(Blue+"Random event:"+Reset, pet.Name, "ran around the room 🏃")
		pet.Energy -= 10
		pet.Hunger += 5
		addXP(pet, 5)
	} else if event == 3 {
		fmt.Println(Purple+"Random event:"+Reset, pet.Name, "found a shiny terminal bug 🐞")
		pet.Happiness += 8
		addXP(pet, 10)
	} else {
		fmt.Println(Cyan+"Random event:"+Reset, pet.Name, "is staring at you silently 👀")
		pet.Hunger += 5
	}
}

func afterAction(pet *Pet) {
	randomEvent(pet)
	fixStats(pet)
	checkMood(*pet)
	showAsciiPet(*pet)
	showStatus(*pet)
	saveAndReport(*pet)
}

func showMenu() {
	fmt.Println("\n" + Bold + "What do you want to do?" + Reset)
	fmt.Println("1. Show status")
	fmt.Println("2. Feed pet")
	fmt.Println("3. Play with pet")
	fmt.Println("4. Let pet sleep")
	fmt.Println("5. Save and exit")
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	pet, err := loadPet(reader)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not load pet:", err)
		os.Exit(1)
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	done := make(chan struct{})
	defer close(done)
	lines := readLines(reader, done)

	fmt.Println(Bold + Cyan + "Welcome to Gotermi 🐹" + Reset)
	fmt.Println("Your terminal pet is alive.")

	showAsciiPet(pet)
	showStatus(pet)

	for {
		showMenu()

		fmt.Print(Cyan + "Enter choice: " + Reset)
		var line string
		var err error
		select {
		case <-signals:
			fmt.Println(Yellow + "\nExit signal received. Saving pet before exit..." + Reset)
			fixStats(&pet)
			if !saveAndReport(pet) {
				os.Exit(1)
			}
			fmt.Println(Green + "Pet saved successfully 💾" + Reset)
			return
		case input, ok := <-lines:
			line, err = input.text, input.err
			if !ok {
				err = io.EOF
			}
		}
		if err != nil && (err != io.EOF || strings.TrimSpace(line) == "") {
			fixStats(&pet)
			if !saveAndReport(pet) {
				os.Exit(1)
			}
			if err != io.EOF {
				fmt.Println(Red+"Error reading input:"+Reset, err)
			}
			break
		}
		choice, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			fmt.Println(Red + "Invalid choice. Please pick 1-5." + Reset)
			continue
		}

		if choice == 1 {
			fixStats(&pet)
			checkMood(pet)
			showAsciiPet(pet)
			showStatus(pet)

		} else if choice == 2 {
			feedPet(&pet)
			afterAction(&pet)

		} else if choice == 3 {
			playWithPet(&pet)
			afterAction(&pet)

		} else if choice == 4 {
			sleepPet(&pet)
			afterAction(&pet)

		} else if choice == 5 {
			fixStats(&pet)
			if !saveAndReport(pet) {
				continue
			}
			fmt.Println(Green + "Pet saved successfully 💾" + Reset)
			fmt.Println(Purple + "Bye bye from " + pet.Name + " 🐹" + Reset)
			break

		} else {
			fmt.Println(Red + "Invalid choice. Use brain. Pick 1-5 😭" + Reset)
		}
	}
}
