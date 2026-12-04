package day04

import (
	"bufio"
	"fmt"
	"io"
)

func min_length(code []byte) int {
	buf := make([]byte, len(code)-1)

	min_len := 1
	for ; min_len < len(code); min_len++ {
		copy(buf, code[:min_len])

		fits := true

		for i, c := range code[min_len:] {
			if c == '?' || buf[i%min_len] == c {
				continue
			} else if buf[i%min_len] == '?' {
				buf[i%min_len] = c
			} else {
				fits = false
				break
			}
		}

		if fits {
			break
		}
	}

	return min_len
}

func Solve(input io.Reader) (string, string, error) {
	scanner := bufio.NewScanner(input)
	total := 0

	full_code := make([]byte, 0)

	for scanner.Scan() {
		total += min_length(scanner.Bytes())
		full_code = append(full_code, scanner.Bytes()...)
	}

	return fmt.Sprint(total), fmt.Sprint(min_length(full_code)), scanner.Err()
}
