package day08

import (
	"aoc2026/internal/helpers"
	"fmt"
	"io"
	"math"
	"strings"
)

func letterAtPos(seed string, pos int64) string {
	seedLength := int64(len(seed))

	// Work backwards with triangle numbers until you find a position that lies
	// with the seed
	for pos > seedLength {
		triangleNum := pos - seedLength
		triangleRoot := int64(math.Round(math.Sqrt(float64(2 * triangleNum))))
		pos = triangleRoot*(triangleRoot+1)/2 + triangleRoot - triangleNum
	}

	return string(seed[pos-1])
}

func Solve(input io.Reader) (string, string, error) {
	data, err := helpers.ReaderToString(input)
	if err != nil {
		return "", "", err
	}

	var seed string
	var start, length int64

	_, err = fmt.Sscanf(data, "Seed: %s\nPassword start: %d\nPassword length: %d\n", &seed, &start, &length)
	if err != nil {
		return "", "", fmt.Errorf("Failed to parse input: %s %d %d", seed, start, length)
	}

	actualStart := start + 100000000000000
	var part1 strings.Builder
	var part2 strings.Builder
	part1.Grow(int(length))
	part2.Grow(int(length))
	for i := int64(0); i < length; i++ {
		part1.WriteString(letterAtPos(seed, start+i))
		part2.WriteString(letterAtPos(seed, actualStart+i))
	}

	return part1.String(), part2.String(), nil
}
