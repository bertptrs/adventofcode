package day03

import (
	"strings"
	"testing"
)

func TestPart1Samples(t *testing.T) {
	samples := map[string]string{
		`#.###
.##.#
##.##
.#.#.
.##.#`: "1",
		`#...#
.....
..#.#
.....
#.#.#`: "2",
		`#.#.#
.....
#.#.#
.....
#.#.#`: "5",
		`#####
#####
#####
#####
#####`: "30",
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

func TestPart1Sample2(t *testing.T) {
	samples := map[string]string{
		`..#..
.....
#...#
.....
..#..`: "1",
		`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`: "6",
		`#.###
.##.#
##.##
.#.#.
.##.#`: "5",
		`#######
#######
#######
#######
#######
#######
#######`: "196",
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
