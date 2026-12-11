package day11

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
)

type condition int

const (
	None condition = iota
	Greater
	Lesser
)

type instruction struct {
	add, accFirst bool
	operand       int64
	cond          condition
	condOperand   int64
}

type numRange struct {
	lower, upper int64
}

func Solve(input io.Reader) (string, string, error) {
	re := regexp.MustCompile(`acc = (acc|[+-]?(?:\d+)) ([+-]) (acc|[+-]?(?:\d+))(?: if acc ([<>]) ([+-]?(?:\d+)))?`)
	scanner := bufio.NewScanner(input)

	acc := int64(2026)
	program := make([]instruction, 0)

	for scanner.Scan() {
		parts := re.FindStringSubmatch(scanner.Text())
		var line instruction
		if parts[1] == "acc" {
			line.accFirst = true
			line.operand, _ = strconv.ParseInt(parts[3], 10, 64)
		} else {
			line.accFirst = false
			line.operand, _ = strconv.ParseInt(parts[1], 10, 64)
		}
		line.add = parts[2] == "+"

		switch parts[4] {
		case ">":
			line.condOperand, _ = strconv.ParseInt(parts[5], 10, 64)
			line.cond = Greater
		case "<":
			line.condOperand, _ = strconv.ParseInt(parts[5], 10, 64)
			line.cond = Lesser
		default:
			line.cond = None
		}
		program = append(program, line)

		newValue := int64(0)

		if line.accFirst {
			newValue = acc
		} else {
			newValue = line.operand
		}

		if line.add {
			if line.accFirst {
				newValue += line.operand
			} else {
				newValue += acc
			}
		} else {
			if line.accFirst {
				newValue -= line.operand
			} else {
				newValue -= acc
			}
		}

		var condition bool
		switch line.cond {
		case None:
			condition = true
		case Greater:
			condition = acc > line.condOperand
		case Lesser:
			condition = acc < line.condOperand
		}

		if condition {
			acc = newValue
		}
	}

	candidates := make([]numRange, 1)
	nextCandidates := make([]numRange, 0)
	candidates[0] = numRange{lower: 2026, upper: 2026}

	for _, line := range slices.Backward(program) {
		nextCandidates = nextCandidates[:0]

		for _, candidate := range candidates {
			var prevValue numRange
			if line.add {
				prevValue.lower = candidate.lower - line.operand
				prevValue.upper = candidate.upper - line.operand
			} else {
				if line.accFirst {
					prevValue.lower = candidate.lower + line.operand
					prevValue.upper = candidate.upper + line.operand
				} else {
					// N.B. this rearranges the order
					prevValue.upper = line.operand - candidate.lower
					prevValue.lower = line.operand - candidate.upper
				}
			}

			switch line.cond {
			case None:
				nextCandidates = append(nextCandidates, prevValue)
			case Greater:
				if candidate.lower <= line.condOperand {
					// Some of the range has skipped the operation
					end := min(candidate.upper, line.condOperand)
					nextCandidates = append(nextCandidates, numRange{lower: candidate.lower, upper: end})
				}
				if prevValue.upper > line.condOperand {
					// Some of the range made it through the operation
					start := max(prevValue.lower, line.condOperand+1)
					nextCandidates = append(nextCandidates, numRange{lower: start, upper: prevValue.upper})

				}
			case Lesser:
				if candidate.upper >= line.condOperand {
					// Some of the range has skipped the operation
					start := max(line.condOperand, candidate.lower)
					nextCandidates = append(nextCandidates, numRange{lower: start, upper: candidate.upper})
				}
				if prevValue.lower < line.condOperand {
					// Some of the range made it through the operation
					end := min(line.condOperand-1, prevValue.upper)
					nextCandidates = append(nextCandidates, numRange{lower: prevValue.lower, upper: end})
				}
			}
		}

		slices.SortFunc(nextCandidates, func(a, b numRange) int {
			if a.lower != b.lower {
				return int(a.lower - b.lower)
			} else {
				return int(a.upper - b.upper)
			}
		})

		candidates = candidates[:0]
		prevEnd := int64(math.MinInt64)

		for _, candidate := range nextCandidates {
			if candidate.lower <= prevEnd+1 {
				// Merge ranges
				prevEnd = max(prevEnd, candidate.upper)
				candidates[len(candidates)-1].upper = prevEnd
			} else {
				// Add new range
				prevEnd = candidate.upper
				candidates = append(candidates, candidate)
			}
		}
	}

	part2 := 0
	for _, candidate := range candidates {
		part2 += int(candidate.upper - candidate.lower + 1)
	}

	return fmt.Sprint(acc), fmt.Sprint(part2), scanner.Err()
}
