package day09

import (
	"aoc2026/internal/helpers"
	"bufio"
	"fmt"
	"io"
)

type direction int

const (
	above direction = 1
	right direction = 2
	below direction = 4
	left  direction = 8
)

func gridCost(grid []byte, width int) int {
	total := 0
CostLoop:
	for i, c := range grid {
		var baseCost int
		x := i % width
		y := i / width
		multiplier := 1 + y + 1000*x
		switch c {
		case '|':
			baseCost = 2
		case '-':
			baseCost = 3
		case 'F':
			baseCost = 5
		case '7':
			baseCost = 7
		case 'L':
			baseCost = 11
		case 'J':
			baseCost = 13
		default:
			continue CostLoop
		}

		total += multiplier * baseCost
	}

	return total
}

func Solve(input io.Reader) (string, string, error) {
	grid := make([]byte, 0)
	scanner := bufio.NewScanner(input)
	var width int

	for scanner.Scan() {
		if len(scanner.Bytes()) > 0 {
			grid = append(grid, scanner.Bytes()...)
			width = len(scanner.Bytes())
		}
	}

	if err := scanner.Err(); err != nil {
		return "", "", err
	}

	height := len(grid) / width

	todo := make([]helpers.Point2, 0)
	writeEntry := func(y, x int, thing byte) {
		grid[y*width+x] = thing
		for _, pos := range []helpers.Point2{helpers.NewPoint2(x-1, y), helpers.NewPoint2(x+1, y), helpers.NewPoint2(x, y-1), helpers.NewPoint2(x, y+1)} {
			if pos.X >= 0 && pos.X < width && pos.Y >= 0 && pos.Y < height && grid[width*pos.Y+pos.X] == '.' {
				todo = append(todo, pos)
			}
		}
	}

	for i, c := range grid {
		x := i % width
		y := i / width

		if c != '.' {
			writeEntry(y, x, c)
		}
	}

	writeEntry(0, 0, 'F')
	writeEntry(0, width-1, '7')
	writeEntry(height-1, 0, 'L')
	writeEntry(height-1, width-1, 'J')

	for len(todo) > 0 {
		current := todo[len(todo)-1]
		todo = todo[:len(todo)-1]

		if grid[current.Y*width+current.X] != '.' {
			continue
		}

		can := left | right | above | below
		var must direction

		if current.X == 0 {
			can &= ^left
		} else {
			switch grid[current.Y*width+current.X-1] {
			case 'J', '|', '7', '#':
				can &= ^left
			case '-', 'F', 'L':
				must |= left
			}
		}

		if current.X == width-1 {
			can &= ^right
		} else {
			switch grid[current.Y*width+current.X+1] {
			case 'J', '-', '7':
				must |= right
			case '|', 'F', 'L', '#':
				can &= ^right
			}
		}

		if current.Y == 0 {
			can &= ^above
		} else {
			switch grid[current.Y*width+current.X-width] {
			case '|', 'F', '7':
				must |= above
			case '-', 'J', 'L', '#':
				can &= ^above
			}
		}

		if current.Y == height-1 {
			can &= ^below
		} else {
			switch grid[current.Y*width+current.X+width] {
			case '|', 'J', 'L':
				must |= below
			case '-', 'F', '7', '#':
				can &= ^below
			}
		}

	OptionLoop:
		for _, option := range []direction{must, can} {
			switch option {
			case left | right:
				writeEntry(current.Y, current.X, '-')
			case above | below:
				writeEntry(current.Y, current.X, '|')
			case left | above:
				writeEntry(current.Y, current.X, 'J')
			case right | above:
				writeEntry(current.Y, current.X, 'L')
			case left | below:
				writeEntry(current.Y, current.X, '7')
			case right | below:
				writeEntry(current.Y, current.X, 'F')
			default:
				continue OptionLoop
			}

			break
		}
	}

	// printGrid(grid, width)

	return fmt.Sprint(gridCost(grid, width)), "", nil
}

func printGrid(grid []byte, width int) {
	height := len(grid) / width
	for y := range height {
		fmt.Println(string(grid[y*width : y*width+width]))
	}
}
