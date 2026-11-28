package main

import (
	"bufio"
	"strconv"
	"strings"
	"testing"
)

func TestLoadedPetPreservesEarnedLevelsAndRemainder(t *testing.T) {
	for _, tc := range []struct{ xp, level, remainder int }{
		{0, 2, 0}, {99, 2, 99}, {100, 3, 0}, {275, 4, 75}, {-5, 2, 0},
	} {
		t.Run(strconv.Itoa(tc.xp), func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			if err := savePet(Pet{Name: "Mochi", Level: 2, XP: tc.xp}); err != nil {
				t.Fatal(err)
			}
			pet, err := loadPet(bufio.NewReader(strings.NewReader("")))
			if err != nil {
				t.Fatal(err)
			}
			if pet.Level != tc.level || pet.XP != tc.remainder {
				t.Fatalf("XP %d loaded as level %d, XP %d; want level %d, XP %d", tc.xp, pet.Level, pet.XP, tc.level, tc.remainder)
			}
			fixStats(&pet)
			if pet.Level != tc.level || pet.XP != tc.remainder {
				t.Fatal("repeated normalization changed progress")
			}
		})
	}
}

func TestAddingXPHandlesMultipleLevelUps(t *testing.T) {
	pet := Pet{Name: "Mochi", Level: 1, XP: 90}
	addXP(&pet, 225)
	if pet.Level != 4 || pet.XP != 15 {
		t.Fatalf("earned XP was lost: %+v", pet)
	}
}
