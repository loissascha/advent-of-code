package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("start")
}

func readLines(input string) ([]int, error) {
	lines := strings.Split(input, "\n")
	result := make([]int, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, nil
}
