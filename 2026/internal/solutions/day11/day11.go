package day11

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
)

func Solve(input io.Reader) (string, string, error) {
	re := regexp.MustCompile(`acc = (acc|[+-]?(?:\d+)) ([+-]) (acc|[+-]?(?:\d+))(?: if acc ([<>]) ([+-]?(?:\d+)))?`)
	scanner := bufio.NewScanner(input)

	acc := int64(2026)
	parseValue := func(value string) int64 {
		if value == "acc" {
			return acc
		} else {
			val, _ := strconv.ParseInt(value, 10, 64)
			return val
		}
	}
	for scanner.Scan() {
		parts := re.FindStringSubmatch(scanner.Text())
		newValue := parseValue(parts[1])
		if parts[2] == "+" {
			newValue += parseValue(parts[3])
		} else {
			newValue -= parseValue(parts[3])
		}
		var condition bool
		switch parts[4] {
		case ">":
			val, _ := strconv.ParseInt(parts[5], 10, 64)
			condition = acc > val
		case "<":
			val, _ := strconv.ParseInt(parts[5], 10, 64)
			condition = acc < val
		default:
			condition = true
		}

		if condition {
			acc = newValue
		}
	}

	return fmt.Sprint(acc), "", scanner.Err()
}
