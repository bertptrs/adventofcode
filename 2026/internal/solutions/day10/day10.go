package day10

import (
	"bufio"
	"container/list"
	"fmt"
	"io"
	"slices"

	"aoc2026/internal/helpers"
)

func Solve(input io.Reader) (string, string, error) {
	product := 1
	scanner := bufio.NewScanner(input)
	buffer := make([]byte, 0)
	width := 0
	for scanner.Scan() {
		bytes := scanner.Bytes()
		if len(bytes) > 0 {
			buffer = append(buffer, scanner.Bytes()...)
			width = len(bytes)
		} else {
			maze := solveMaze(buffer, width)
			product *= maze
			buffer = buffer[:0]
		}
	}

	product *= solveMaze(buffer, width)

	return fmt.Sprint(product), "", scanner.Err()
}

func solveMaze(grid []byte, width int) int {
	total := 0
	nextPos := slices.Index(grid, '@')
	for scanned := 0; nextPos != -1; nextPos = slices.Index(grid[scanned:], '@') {
		pos := scanned + nextPos
		scanned = pos + 1

		solved := solveRobot(grid, width, pos)
		total += solved
	}
	return total
}

func solveRobot(grid []byte, width, pos int) int {
	visited := helpers.NewBitSet(len(grid))
	visited.Insert(pos)

	// Linked list as FIFO queue, ugh
	todo := list.New()
	todo.PushBack([2]int{pos, 0})

	for todo.Len() > 0 {
		current := todo.Front().Value.([2]int)
		todo.Remove(todo.Front())

		currentPos := current[0]
		currentDist := current[1]

		for _, next := range [...]int{currentPos - 1, currentPos + 1, currentPos - width, currentPos + width} {
			// No need for bounds checking, layer of crystals
			switch grid[next] {
			case 'S':
				return currentDist + 1
			case '#':
				// Do nothing
			default:
				if !visited.Contains(next) {
					visited.Insert(next)
					todo.PushBack([2]int{next, currentDist + 1})
				}
			}
		}
	}

	helpers.PrintGrid(grid, width)

	panic("Did not reach shelter")
}
