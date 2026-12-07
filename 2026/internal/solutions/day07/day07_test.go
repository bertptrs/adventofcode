package day07

import (
	"os"
	"testing"
)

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

	part1_expected := "10185,13797"
	// part2_expected := "35332647"

	if part1 != part1_expected {
		t.Errorf("Part one did not match, wanted: %s, got: %s", part1_expected, part1)
	}
	// if part2 != part2_expected {
	// 	t.Errorf("Part two did not match, wanted: %s, got: %s", part2_expected, part2)
	// }
}
