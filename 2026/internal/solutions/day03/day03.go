package day03

import (
	"bufio"
	"fmt"
	"io"
)

type Point2 struct {
	X, Y int
}

func NewPoint2(x, y int) Point2 {
	return Point2{X: x, Y: y}
}

func Solve(input io.Reader) (string, string, error) {
	scanner := bufio.NewScanner(input)

	trees := make(map[Point2]struct{})

	y := 0
	for scanner.Scan() {
		row := scanner.Bytes()

		if len(row) > 0 {
			for x, pos := range row {
				if pos == '#' {
					trees[NewPoint2(x, y)] = struct{}{}
				}
			}
		}

		y += 1
	}

	if err := scanner.Err(); err != nil {
		return "", "", err
	}

	num_squares := 0
	num_rotated := 0

	for top_left := range trees {
		for top_right := range trees {
			dx := top_right.X - top_left.X
			dy := top_right.Y - top_left.Y

			if dx <= 0 || dy < 0 {
				continue
			}

			bottom_left := NewPoint2(top_left.X-dy, top_left.Y+dx)
			bottom_right := NewPoint2(top_right.X-dy, top_right.Y+dx)

			if _, ok := trees[bottom_left]; !ok {
				continue
			}

			if _, ok := trees[bottom_right]; !ok {
				continue
			}

			num_rotated += 1
			if dy == 0 {
				num_squares += 1
			}
		}
	}

	return fmt.Sprint(num_squares), fmt.Sprint(num_rotated), nil
}
