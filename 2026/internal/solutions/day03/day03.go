package day03

import (
	"bufio"
	"fmt"
	"io"
	"slices"
)

type Point2 struct {
	X, Y int
}

func NewPoint2(x, y int) Point2 {
	return Point2{X: x, Y: y}
}

func compare_point(e, t Point2) int {
	// assume sorted by y, then x
	if e.Y == t.Y {
		return e.X - t.X
	} else {
		return e.Y - t.Y
	}
}

func Solve(input io.Reader) (string, string, error) {
	scanner := bufio.NewScanner(input)

	trees := make([]Point2, 0)

	height := 0
	width := 0
	for ; scanner.Scan(); height++ {
		row := scanner.Bytes()

		if len(row) > 0 {
			width = len(row)
		}

		for x, pos := range row {
			if pos == '#' {
				trees = append(trees, NewPoint2(x, height))
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return "", "", err
	}

	num_squares := 0
	num_rotated := 0

	tree_exists := func(t Point2) bool {
		_, ok := slices.BinarySearchFunc(trees, t, compare_point)
		return ok
	}

	for i, top_left := range trees {
		for _, top_right := range trees[i+1:] {
			dx := top_right.X - top_left.X
			dy := top_right.Y - top_left.Y

			if dx <= 0 {
				continue
			}

			x1 := top_left.X - dy
			y1 := top_left.Y + dx
			x2 := top_right.X - dy
			y2 := top_right.Y + dx

			if x1 < 0 || x1 >= width || x2 < 0 || x2 >= width || y1 < 0 || y1 >= height || y2 < 0 || y2 >= height || !tree_exists(NewPoint2(x1, y1)) || !tree_exists(NewPoint2(x2, y2)) {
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
