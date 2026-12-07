package day07

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"

	"gonum.org/v1/gonum/mat"
)

func parseInput(input io.Reader) (*mat.Dense, *mat.Dense, map[string]int, error) {
	_ = mat.NewDense(2, 2, nil)
	scanner := bufio.NewScanner(input)
	nameMapping := make(map[string]int)
	bx := make([]float64, 0)
	by := make([]float64, 0)
	entries := make([][3]int, 0)

	getMapping := func(name string) int {
		if id, ok := nameMapping[name]; ok {
			return id
		}
		nextId := len(nameMapping)
		nameMapping[name] = nextId
		return nextId
	}

	re := regexp.MustCompile(`(\w+) is (?:(at (\d+),(\d+))|(([+-]\d+),([+-]\d+) from (\w+))|(between (\w+) and (\w+)))`)

	for eq := 0; scanner.Scan(); eq++ {
		match := re.FindStringSubmatch(scanner.Text())
		dest := match[1]
		destId := getMapping(dest)

		if len(match[2]) > 0 {
			x, _ := strconv.Atoi(match[3])
			y, _ := strconv.Atoi(match[4])
			entries = append(entries, [3]int{eq, destId, 1})
			bx = append(bx, float64(x))
			by = append(by, float64(y))
		} else if len(match[5]) > 0 {
			dx, _ := strconv.Atoi(match[6])
			dy, _ := strconv.Atoi(match[7])
			rel := match[8]
			relId := getMapping(rel)
			entries = append(entries, [3]int{eq, destId, 1}, [3]int{eq, relId, -1})
			bx = append(bx, float64(dx))
			by = append(by, float64(dy))
		} else {
			rel1 := match[10]
			rel2 := match[11]
			id1 := getMapping(rel1)
			id2 := getMapping(rel2)
			entries = append(entries, [3]int{eq, destId, 2}, [3]int{eq, id1, -1}, [3]int{eq, id2, -1})
			bx = append(bx, 0.0)
			by = append(by, 0.0)
		}
	}

	matA := mat.NewDense(len(bx), len(nameMapping), nil)
	for _, entry := range entries {
		matA.Set(entry[0], entry[1], float64(entry[2]))
	}

	matB := mat.NewDense(len(bx), 2, nil)
	matB.SetCol(0, bx)
	matB.SetCol(1, by)

	return matA, matB, nameMapping, scanner.Err()
}

func Solve(input io.Reader) (string, string, error) {
	matA, matB, nameMapping, err := parseInput(input)
	if err != nil {
		return "", "", err
	}

	var matX mat.Dense
	matX.Solve(matA, matB)

	formatPart := func(name string) string {
		id := nameMapping[name]
		return fmt.Sprintf("%d,%d", int(matX.At(id, 0)), int(matX.At(id, 1)))
	}

	return formatPart("SHOVEL"), formatPart("X"), nil
}
