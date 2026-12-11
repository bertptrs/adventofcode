package day11

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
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

	candidates := make([]int64, 1)
	candidates[0] = 2026

	for ic := len(program) - 1; ic >= 0; ic-- {
		fmt.Println("Line", ic, "input", len(candidates))
		line := program[ic]
		nextCandidates := make([]int64, 0, len(candidates))

		for _, candidate := range candidates {
			var prevValue int64
			if line.add {
				prevValue = candidate - line.operand
			} else {
				if line.accFirst {
					prevValue = candidate + line.operand
				} else {
					prevValue = line.operand - candidate
				}
			}

			switch line.cond {
			case None:
				nextCandidates = append(nextCandidates, prevValue)
			case Greater:
				if candidate <= line.condOperand {
					nextCandidates = append(nextCandidates, candidate)
				}
				if prevValue > line.condOperand {
					nextCandidates = append(nextCandidates, prevValue)
				}
			case Lesser:
				if candidate >= line.condOperand {
					nextCandidates = append(nextCandidates, candidate)
				}
				if prevValue < line.condOperand {
					nextCandidates = append(nextCandidates, prevValue)
				}
			}
		}

		candidates = nextCandidates
	}

	fmt.Println(candidates)

	return fmt.Sprint(acc), fmt.Sprint(len(candidates)), scanner.Err()
}
