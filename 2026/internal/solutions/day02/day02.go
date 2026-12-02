package day02

import (
	"bufio"
	"fmt"
	"io"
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

	reader := bufio.NewReader(input)
	pos := 0
	offset_counts := [6]int{0, 0, 0, 0, 0, 0}
	current := 0

	for {
		c, _, err := reader.ReadRune()
		if err != nil {
			if err == io.EOF {
				break
			}
			return "", "", err
		} else if c == '\n' {
			break
		}

		rune_offset := offset[c]
		offset_counts[rune_offset] += 1
		jump := (rune_offset-current+5)%6 + 1
		pos += jump
		current = rune_offset
	}

	rearranged := 6 * offset_counts[0]
	prev := 6

	for idx := 5; idx > 0; idx -= 1 {
		available := offset_counts[idx]

		if available > 0 {
			bonus := idx - prev + 6
			rearranged += bonus + 6*(available-1)
			prev = idx
		}
	}

	return fmt.Sprint(pos), fmt.Sprint(rearranged), nil
}
