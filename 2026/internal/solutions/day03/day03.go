package day03

import (
	"bufio"
	"fmt"
	"io"
)

func Solve(input io.Reader) (string, string, error) {
	scanner := bufio.NewScanner(input)

	forest := make([][]byte, 0)

	for scanner.Scan() {
		row := scanner.Bytes()

		if len(row) > 0 {
			new := make([]byte, len(row))
			copy(new, row)
			forest = append(forest, new)
		}
	}

	if err := scanner.Err(); err != nil {
		return "", "", err
	}

	height := len(forest)
	num_squares := 0

	in_row := make([]int, 0)

	for y, row := range forest {
		in_row = in_row[:0]

		for x, pos := range row {
			if pos != '#' {
				continue
			}

			for _, left := range in_row {
				side := x - left
				if y+side >= height {
					continue
				}

				if forest[y+side][left] == '#' && forest[y+side][x] == '#' {
					num_squares += 1
				}
			}

			in_row = append(in_row, x)
		}
	}

	return fmt.Sprint(num_squares), "", nil
}
