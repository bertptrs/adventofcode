package day01

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strconv"
)

func Solve(input io.Reader) (string, string, error) {
	scanner := bufio.NewScanner(input)
	counts := make(map[string]int)

	for scanner.Scan() {
		counts[scanner.Text()] += 1
	}

	// TODO: handle
	err := scanner.Err()
	if err != nil {
		return "", "", err
	}

	count_list := make([][2]int, len(counts))

	i := 0

	for key, value := range counts {
		id, _ := strconv.Atoi(key)
		count_list[i][0] = value
		count_list[i][1] = id
		i += 1
	}

	slices.SortFunc(count_list, func(a, b [2]int) int {
		return a[0] - b[0]
	})

	high_product := 1
	for _, entry := range count_list[len(count_list)-3:] {
		high_product *= entry[1]
	}

	low_product := 1
	for _, entry := range count_list[:3] {
		low_product *= entry[1]
	}

	return fmt.Sprint(high_product), fmt.Sprint(low_product), nil
}
