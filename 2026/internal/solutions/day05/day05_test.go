package day05

import (
	"os"
	"testing"
)

func TestTransform(t *testing.T) {
	cases := map[[3]int]int{
		{101, 1, 8}: 808,
		{0, 0, 5}:   5,
	}
	for input, expected := range cases {
		if n := transform(input[0], input[1], input[2]); n != expected {
			t.Errorf("Error applying [%d->%d](%d), expected %d", input[1], input[2], input[0], expected)
		}
	}
}

func TestOct(t *testing.T) {
	expected := 173
	if n := oct(123); n != expected {
		t.Error("Error applying oct, expected", expected, "got", n)
	}
}

func TestSample(t *testing.T) {
	input, err := os.Open("sample.txt")

	if err != nil {
		t.Error(err)
		return
	}

	t.Cleanup(func() { input.Close() })

	part1, part2, err := Solve(input)

	if err != nil {
		t.Error(err)
	}

	part1_expected := "4268"
	part2_expected := "35332647"

	if part1 != part1_expected {
		t.Errorf("Part one did not match, wanted: %s, got: %s", part1_expected, part1)
	}
	if part2 != part2_expected {
		t.Errorf("Part two did not match, wanted: %s, got: %s", part2_expected, part2)
	}
}
