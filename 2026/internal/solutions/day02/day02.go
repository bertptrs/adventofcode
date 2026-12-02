package day02

import (
	"fmt"
	"io"
	"strings"
)

func Solve(input io.Reader) (string, string, error) {
	offset := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	buf := new(strings.Builder)
	_, err := io.Copy(buf, input)

	if err != nil {
		return "", "", err
	}

	program := strings.TrimSpace(buf.String())
	pos := 0
	offset_counts := [6]int{0, 0, 0, 0, 0, 0}

	for _, c := range program {
		rune_offset := offset[c]
		offset_counts[rune_offset] += 1
		jump := (rune_offset-pos%6+5)%6 + 1
		pos += jump
	}

	rearranged := 6 * offset_counts[0]
	prev := 6

	for idx := 5; idx > 0; idx -= 1 {
		available := offset_counts[idx]

		if available > 0 {
			bonus := (idx - prev + 6) % 6
			rearranged += bonus + 6*(available-1)
			prev = idx
		}
	}

	return fmt.Sprint(pos), fmt.Sprint(rearranged), nil
}
