package day05

import (
	"fmt"
	"io"
	"regexp"
	"strconv"

	"aoc2026/internal/helpers"
)

type operation int

const (
	appendNum operation = iota
	multiplyNum
	divideNum
	transformNum
)

type button struct {
	op       operation
	op1, op2 int
}

func newButton(op operation, op1, op2 int) button {
	return button{op: op, op1: op1, op2: op2}
}

func transform(n, original, replacement int) int {
	if original == 0 && n == 0 {
		return replacement
	}

	for pos := 1; pos <= n; pos *= 10 {
		digit := (n / pos) % 10
		if digit == original {
			n += (replacement - original) * pos
		}
	}

	return n
}

func backspace(n int) int {
	return n / 10
}

func oct(n int) int {
	digits := 1
	for ; 1<<(3*digits) < n; digits += 1 {
	}

	new := 0
	for digit := digits - 1; digit >= 0; digit-- {
		current := (n >> (3 * digit)) & 0x7
		new *= 10
		new += current
	}

	return new
}

func (b *button) transform(n int) int {
	switch b.op {
	case appendNum:
		return n*10 + b.op1
	case multiplyNum:
		return n * b.op1
	case divideNum:
		return n / b.op1
	default:
		return transform(n, b.op1, b.op2)
	}
}

func readButtons(input io.Reader) ([]button, error) {
	re := regexp.MustCompile(`\[([/*])?(\d)(->(\d))?\]`)
	data, err := helpers.ReaderToString(input)

	buttons := make([]button, 0)

	for _, parsed := range re.FindAllStringSubmatch(data, -1) {
		op1, _ := strconv.Atoi(parsed[2])
		var op2 int
		var op operation

		switch parsed[1] {
		case "*":
			op = multiplyNum
		case "/":
			op = divideNum
		default:
			if parsed[3] != "" {
				op = transformNum
				p2, _ := strconv.Atoi(parsed[4])
				op2 = p2
			} else {
				op = appendNum
			}
		}

		buttons = append(buttons, newButton(op, op1, op2))
	}

	return buttons, err
}

func Solve(input io.Reader) (string, string, error) {
	// Assumption: we will always have [oct] and [bkspc] buttons. We won't match
	// for those.
	buttons, err := readButtons(input)

	seen := make(map[int]struct{})
	seen[0] = struct{}{}

	todo := make([]int, 1)
	next := make([]int, 0)

	enqueue := func(n int) {
		if n > 9999 {
			// Out of bounds
			return
		}
		if _, ok := seen[n]; ok {
			// Already seen
			return
		}

		seen[n] = struct{}{}
		next = append(next, n)
	}

	for range 3 {
		for _, current := range todo {
			for _, button := range buttons {
				new := button.transform(current)
				enqueue(new)
			}

			enqueue(backspace(current))
			enqueue(oct(current))
		}
		temp := todo
		todo = next
		next = temp[:0]
	}

	after_three := 0
	for n := range seen {
		after_three += n
	}

	for len(todo) > 0 {
		for _, current := range todo {
			for _, button := range buttons {
				new := button.transform(current)
				enqueue(new)
			}

			enqueue(backspace(current))
			enqueue(oct(current))
		}
		temp := todo
		todo = next
		next = temp[:0]
	}

	final := 0
	for n := range seen {
		final += n
	}

	return fmt.Sprint(after_three), fmt.Sprint(final), err
}
