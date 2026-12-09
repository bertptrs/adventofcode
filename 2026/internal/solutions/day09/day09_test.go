package day09

import (
	"os"
	"testing"
)

func TestGridCost(t *testing.T) {
	expected := 50104
	actual := gridCost([]byte("F-7|#|L-J"), 3)

	if expected != actual {
		t.Errorf("Error computing cost, expected %d got %d", expected, actual)
	}
}

func TestSample(t *testing.T) {
	input, err := os.Open("sample.txt")

	if err != nil {
		t.Error(err)
		return
	}

	t.Cleanup(func() { input.Close() })

	part1, _, err := Solve(input)

	if err != nil {
		t.Error(err)
	}

	part1_expected := "1853455"

	if part1 != part1_expected {
		t.Errorf("Part one did not match, wanted: %s, got: %s", part1_expected, part1)
	}
}
