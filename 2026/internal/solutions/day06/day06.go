package day06

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"aoc2026/internal/helpers"
)

type connectionsMap map[int][]int
type lightMap []int

func findCorner(m connectionsMap) int {
	for u, links := range m {
		if len(links) == 2 {
			return u
		}
	}

	panic("No valid corner piece found")
}

func findRect(input io.Reader) (lightMap, int, error) {
	scanner := bufio.NewScanner(input)
	connections := make(connectionsMap)

	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), "-")
		source, _ := strconv.Atoi(parts[0])

		for sink_str := range strings.SplitSeq(parts[1], ",") {
			sink, _ := strconv.Atoi(sink_str)
			connections[source] = append(connections[source], sink)
			connections[sink] = append(connections[sink], source)
		}
	}

	if err := scanner.Err(); err != nil {
		return make(lightMap, 0), 0, err
	}

	lightMap := make([]int, 0)
	prev := findCorner(connections)
	lightMap = append(lightMap, prev)

	used := make(map[int]struct{})
	used[prev] = struct{}{}

	// Fill out the first row by making sure we connect to the previous and that we're not an inner piece (degree == 4)
RowLoop:
	for {
		for _, light := range connections[prev] {
			if len(connections[light]) != 4 {
				if _, ok := used[light]; ok {
					// already used this light, move on
					continue
				}

				used[light] = struct{}{}
				lightMap = append(lightMap, light)
				prev = light

				if len(connections[light]) == 2 {
					// Found the second corner
					break RowLoop
				} else {
					continue RowLoop
				}
			}
		}
		panic("Did not find a light to add")
	}

	width := len(lightMap)

	// Avoid reallocating the light map after we start
	lightMap = helpers.SliceReserve(lightMap, width*width)

	for {
		// This will "pretend" that, for the first element, the element that is on top is also to
		// the left. This is equivalent for the calculation and saves special-casing the first row.
		prev = lightMap[len(lightMap)-width]

	NewRowLoop:
		for _, above := range lightMap[len(lightMap)-width:] {
			lightsAbove := connections[above]
			for _, light := range connections[prev] {
				if _, ok := used[light]; !ok && slices.Contains(lightsAbove, light) {
					lightMap = append(lightMap, light)
					used[light] = struct{}{}
					prev = light
					continue NewRowLoop
				}
			}

			panic("Did not find new element to add")
		}

		if len(connections[prev]) == 2 {
			// Arrived at the bottom right corner
			break
		}
	}

	return lightMap, width, nil
}

func part1(m lightMap, width int) int {
	height := len(m) / width

	return m[height/2*width+width/2]
}

func signAndOffset(vs, dvs []int) (int, int) {
	var sign int
	if vs[1]-vs[0] == dvs[1]-dvs[0] {
		sign = 1
	} else {
		sign = -1
	}

	offset := dvs[0] - vs[0]*sign

	// sanity check
	for i := range 3 {
		if vs[i]*sign+offset != dvs[i] {
			panic("Inconsistent answer")
		}
	}

	return sign, offset
}

func attemptFit(xs, ys [4]int) string {
	dxs := [3]int{47, 29, 56}
	dys := [3]int{30, 59, 35}

	xSign, xOffset := signAndOffset(xs[1:], dxs[:])
	ySign, yOffset := signAndOffset(ys[1:], dys[:])

	return fmt.Sprintf("%d,%d", xs[0]*xSign+xOffset, ys[0]*ySign+yOffset)
}

func Solve(input io.Reader) (string, string, error) {
	m, width, err := findRect(input)
	if err != nil {
		return "", "", err
	}

	var xs, ys [4]int
	for i, light := range m {
		y := i / width
		x := i % width
		if 1 <= light && light <= 3 {
			xs[light] = x
			ys[light] = y
		} else if light == 2026 {
			xs[0] = x
			ys[0] = y
		}
	}

	var coords string
	switch helpers.AbsInt(xs[2] - xs[1]) {
	case 29:
		coords = attemptFit(ys, xs)
	case 18:
		coords = attemptFit(xs, ys)
	default:
		panic(fmt.Sprintf("Invalid solution, x-distance between 1 and 2 is %d", helpers.AbsInt(xs[2]-xs[1])))
	}

	return fmt.Sprint(part1(m, width)), coords, nil
}
