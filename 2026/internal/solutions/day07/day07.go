package day07

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"

	"aoc2026/internal/helpers"
)

type definitionOp int

const (
	exactPosition definitionOp = iota
	relativePosition
	betweenTwo
)

type positioning struct {
	op         definitionOp
	coords     helpers.Point2
	rel1, rel2 string
}

func parseInput(input io.Reader) (map[string]positioning, error) {
	scanner := bufio.NewScanner(input)
	positionings := make(map[string]positioning)

	re := regexp.MustCompile(`(\w+) is (?:(at (\d+),(\d+))|(([+-]\d+),([+-]\d+) from (\w+))|(between (\w+) and (\w+)))`)

	for scanner.Scan() {
		match := re.FindStringSubmatch(scanner.Text())
		dest := match[1]
		var coords helpers.Point2
		var rel1, rel2 string
		var op definitionOp

		if len(match[2]) > 0 {
			op = exactPosition
			x, _ := strconv.Atoi(match[3])
			y, _ := strconv.Atoi(match[4])
			coords = helpers.NewPoint2(x, y)
		} else if len(match[5]) > 0 {
			op = relativePosition
			dx, _ := strconv.Atoi(match[6])
			dy, _ := strconv.Atoi(match[7])
			rel1 = match[8]
			coords = helpers.NewPoint2(dx, dy)
		} else {
			op = betweenTwo
			rel1 = match[10]
			rel2 = match[11]
		}

		positionings[dest] = positioning{
			op:     op,
			coords: coords,
			rel1:   rel1,
			rel2:   rel2,
		}
	}

	return positionings, scanner.Err()
}

func findPosition(node string, positionings map[string]positioning, memo map[string]helpers.Point2) helpers.Point2 {
	if pos, ok := memo[node]; ok {
		return pos
	}

	p := positionings[node]
	var pos helpers.Point2

	switch p.op {
	case exactPosition:
		pos = p.coords
	case relativePosition:
		ref := findPosition(p.rel1, positionings, memo)
		pos = helpers.NewPoint2(p.coords.X+ref.X, p.coords.Y+ref.Y)
	case betweenTwo:
		ref1 := findPosition(p.rel1, positionings, memo)
		ref2 := findPosition(p.rel2, positionings, memo)
		pos = helpers.NewPoint2((ref1.X+ref2.X)/2, (ref1.Y+ref2.Y)/2)
	}

	memo[node] = pos
	return pos
}

func Solve(input io.Reader) (string, string, error) {
	positionings, err := parseInput(input)
	if err != nil {
		return "", "", err
	}

	memo := make(map[string]helpers.Point2)

	return fmt.Sprint(findPosition("SHOVEL", positionings, memo)), fmt.Sprint(findPosition("X", positionings, memo)), nil
}
