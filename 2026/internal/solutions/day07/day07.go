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
	dest       string
	op         definitionOp
	coords     helpers.Point2
	rel1, rel2 string
}

func parseInput(input io.Reader) ([]positioning, error) {
	scanner := bufio.NewScanner(input)
	positionings := make([]positioning, 0)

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

		positionings = append(positionings, positioning{
			dest:   dest,
			op:     op,
			coords: coords,
			rel1:   rel1,
			rel2:   rel2,
		})
	}

	return positionings, scanner.Err()
}

func Solve(input io.Reader) (string, string, error) {
	positionings, err := parseInput(input)
	if err != nil {
		return "", "", err
	}

	positions := make(map[string]helpers.Point2)
	rules := make(map[string][]positioning)

	toExpand := make([]string, 0)

	for _, p := range positionings {
		switch p.op {
		case exactPosition:
			positions[p.dest] = p.coords
			toExpand = append(toExpand, p.dest)
		case relativePosition:
			rules[p.dest] = append(rules[p.dest], p)
			rules[p.rel1] = append(rules[p.rel1], p)
		case betweenTwo:
			rules[p.dest] = append(rules[p.dest], p)
			rules[p.rel1] = append(rules[p.rel1], p)
			rules[p.rel2] = append(rules[p.rel2], p)
		}
	}

	for len(toExpand) > 0 {
		// Manual pop
		current := toExpand[len(toExpand)-1]
		toExpand = toExpand[:len(toExpand)-1]
		pos := positions[current]

	RuleLoop:
		for _, p := range rules[current] {
			var newPos helpers.Point2
			var newState string
			switch p.op {
			case relativePosition:
				if current == p.dest {
					newState = p.rel1
					newPos = helpers.NewPoint2(pos.X-p.coords.X, pos.Y-p.coords.Y)
				} else {
					newState = p.dest
					newPos = helpers.NewPoint2(pos.X+p.coords.X, pos.Y+p.coords.Y)
				}
			case betweenTwo:
				if centerPos, ok := positions[p.dest]; ok {
					var helperPos helpers.Point2

					if npos, ok := positions[p.rel1]; ok {
						helperPos = npos
						newState = p.rel2
					} else if npos, ok := positions[p.rel2]; ok {
						helperPos = npos
						newState = p.rel1
					} else {
						continue RuleLoop
					}

					dx := centerPos.X - helperPos.X
					dy := centerPos.Y - helperPos.Y
					newPos = helpers.NewPoint2(centerPos.X+dx, centerPos.Y+dy)
				} else {
					pos1, ok1 := positions[p.rel1]
					pos2, ok2 := positions[p.rel2]
					if ok1 && ok2 {
						newState = p.dest
						newPos = helpers.NewPoint2((pos1.X+pos2.X)/2, (pos1.Y+pos2.Y)/2)
					} else {
						continue RuleLoop
					}
				}
			}

			if _, ok := positions[newState]; !ok {
				positions[newState] = newPos
				toExpand = append(toExpand, newState)
			} else if positions[newState] != newPos {
				panic("Inconsistent state")
			}
		}
	}

	return fmt.Sprint(positions["SHOVEL"]), fmt.Sprint(positions["X"]), nil
}
