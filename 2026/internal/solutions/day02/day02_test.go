package day02

import (
	"strings"
	"testing"
)

func TestPart1Samples(t *testing.T) {
	samples := map[string]string{
		"obbvb":  "16",
		"roygbv": "11",
		"vbgyor": "30",
		"vvvvvv": "35",
	}

	for input, expected := range samples {
		part1, _, err := Solve(strings.NewReader(input))

		if err != nil {
			t.Errorf("Failure while running sample %s: %s", input, err)
		} else if part1 != expected {
			t.Errorf("Wrong answer for sample %s: wanted '%s' got '%s'", input, expected, part1)
		}
	}
}

func TestPart2Samples(t *testing.T) {
	samples := map[string]string{
		"rybryb":             "32",
		"vrvbvg":             "33",
		"groovyyoyo":         "55",
		"roygbvroygbvroygbv": "103",
	}

	for input, expected := range samples {
		_, part2, err := Solve(strings.NewReader(input))

		if err != nil {
			t.Errorf("Failure while running sample %s: %s", input, err)
		} else if part2 != expected {
			t.Errorf("Wrong answer for sample %s: wanted '%s' got '%s'", input, expected, part2)
		}
	}
}
