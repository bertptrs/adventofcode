package day10

import (
	"bufio"
	"container/heap"
	"fmt"
	"io"
	"slices"

	"aoc2026/internal/helpers"
)

func Solve(input io.Reader) (string, string, error) {
	product1 := 1
	product2 := 1
	scanner := bufio.NewScanner(input)
	buffer := make([]byte, 0)
	width := 0
	for scanner.Scan() {
		bytes := scanner.Bytes()
		if len(bytes) > 0 {
			buffer = append(buffer, scanner.Bytes()...)
			width = len(bytes)
		} else {
			maze1, maze2 := solveMaze(buffer, width)
			fmt.Println("Maze", maze2)
			product1 *= maze1
			product2 *= maze2
			buffer = buffer[:0]
		}
	}

	maze1, maze2 := solveMaze(buffer, width)

	product1 *= maze1
	product2 *= maze2

	return fmt.Sprint(product1), fmt.Sprint(product2), scanner.Err()
}

func solveMaze(grid []byte, width int) (int, int) {
	total := 0
	nextPos := slices.Index(grid, '@')
	starts := make([]int, 0)

	for scanned := 0; nextPos != -1; nextPos = slices.Index(grid[scanned:], '@') {
		pos := scanned + nextPos
		starts = append(starts, pos)
		scanned = pos + 1

		solved := solveRobot(grid, width, pos)
		total += solved
	}

	simultaneous := solveSimultaneous(grid, width, starts)

	return total, simultaneous
}

type searchState struct {
	estimate, distance int
	positions          []int
}

// Stupid workaround for go not having hashable slices
func (s searchState) PositionHash(base int) int64 {
	hash := int64(0)
	for _, pos := range s.positions {
		hash *= int64(base)
		hash += int64(pos)
	}

	return hash
}

type priorityQueue []searchState

func (p priorityQueue) Len() int { return len(p) }

func (p priorityQueue) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

func (p priorityQueue) Less(i, j int) bool {
	if p[i].estimate != p[j].estimate {
		return p[i].estimate < p[j].estimate
	}

	return p[i].distance < p[j].distance
}

func (p *priorityQueue) Push(x any) {
	*p = append(*p, x.(searchState))
}

func (p *priorityQueue) Pop() any {
	old := *p
	n := len(old)
	x := old[n-1]
	*p = old[:n-1]
	return x
}

func solveSimultaneous(grid []byte, width int, starts []int) int {
	visited := make(map[int64]struct{})
	distanceMap := computeDistanceMap(grid, width)

	estimate := func(positions []int) int {
		guess := 0
		for _, pos := range positions {
			guess = max(distanceMap[pos], guess)
		}

		return guess
	}

	todo := new(priorityQueue)

	initial := searchState{
		positions: append([]int(nil), starts...),
		distance:  0,
		estimate:  estimate(starts),
	}

	visited[int64(initial.PositionHash(len(grid)))] = struct{}{}
	heap.Push(todo, initial)

	for todo.Len() > 0 {
		state := heap.Pop(todo).(searchState)

		allAtShelter := true
		for _, pos := range state.positions {
			if grid[pos] != 'S' {
				allAtShelter = false
				break
			}
		}

		if allAtShelter {
			return state.distance
		}

		for _, move := range [4]int{-1, 1, -width, width} {
			newPositions := append([]int(nil), state.positions...)

			for i, pos := range newPositions {
				if grid[pos+move] != '#' {
					newPositions[i] = pos + move
				}
			}

			newState := searchState{
				distance:  state.distance + 1,
				estimate:  estimate(newPositions) + state.distance + 1,
				positions: newPositions,
			}

			hash := newState.PositionHash(len(grid))

			if _, ok := visited[hash]; ok {
				continue
			}

			visited[hash] = struct{}{}
			heap.Push(todo, newState)
		}
	}

	panic("unimplemented")
}

func computeDistanceMap(grid []byte, width int) []int {
	distanceMap := make([]int, len(grid))
	helpers.SliceFill(distanceMap, -1)
	var scanTodo helpers.VecDeque[[2]int]

	// First do a BFS to figure out how far every tile is away from their shelter
	nextPos := slices.Index(grid, 'S')
	for scanned := 0; nextPos != -1; nextPos = slices.Index(grid[scanned:], 'S') {
		pos := scanned + nextPos
		scanTodo.PushBack([2]int{pos, 0})
		distanceMap[pos] = 0
		scanned = pos + 1
	}

	for scanTodo.Len() > 0 {
		current := scanTodo.PopFront()
		currentPos := current[0]
		currentDist := current[1]

		for _, next := range [...]int{currentPos - 1, currentPos + 1, currentPos - width, currentPos + width} {
			// No need for bounds checking, layer of crystals
			switch grid[next] {
			case 'S':
				// Do nothing
			case '#':
				// Do nothing
			default:
				if distanceMap[next] == -1 {
					distanceMap[next] = currentDist + 1
					scanTodo.PushBack([2]int{next, currentDist + 1})
				}
			}
		}
	}

	return distanceMap
}

func solveRobot(grid []byte, width, pos int) int {
	visited := helpers.NewBitSet(len(grid))
	visited.Insert(pos)

	// Linked list as FIFO queue, ugh
	var todo helpers.VecDeque[[2]int]
	todo.PushBack([2]int{pos, 0})

	for todo.Len() > 0 {
		current := todo.PopFront()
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
