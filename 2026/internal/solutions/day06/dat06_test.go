package day06

import (
	"os"
	"testing"
)

func TestSamplePart1(t *testing.T) {
	input, err := os.Open("sample.txt")

	if err != nil {
		t.Error(err)
		return
	}

	t.Cleanup(func() { input.Close() })

	m, width, err := findRect(input)

	if err != nil {
		t.Error(err)
	}

	part1_expected := 6
	part1 := part1(m, width)

	if part1 != part1_expected {
		t.Errorf("Part one did not match, wanted: %d, got: %d", part1_expected, part1)
	}
}
