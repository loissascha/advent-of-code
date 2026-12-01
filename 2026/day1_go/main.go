package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	c, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	numbers, err := readLines(string(c))
	if err != nil {
		panic(err)
	}

	m, err := getMap(numbers)
	if err != nil {
		panic(err)
	}

	numbs := getNumbs(m)
	sortNumbsByHighest(numbs)
	result := multiplyTop3(numbs)

	fmt.Println("part1 result: ", result)

	sortNumbsByLowerst(numbs)
	result = multiplyTop3(numbs)
	fmt.Println("part2 result: ", result)
}

type Numb struct {
	Number int
	Count  int
}

func getNumbs(input map[int]int) []Numb {
	result := make([]Numb, 0, len(input))
	for k, v := range input {
		result = append(result, Numb{
			Number: k,
			Count:  v,
		})
	}
	return result
}

func sortNumbsByHighest(input []Numb) {
	slices.SortFunc(input, func(a Numb, b Numb) int {
		if a.Count < b.Count {
			return 1
		}
		if a.Count > b.Count {
			return -1
		}
		return 0
	})
}

func sortNumbsByLowerst(input []Numb) {
	slices.SortFunc(input, func(a Numb, b Numb) int {
		if a.Count < b.Count {
			return -1
		}
		if a.Count > b.Count {
			return 1
		}
		return 0
	})
}

func multiplyTop3(input []Numb) int64 {
	var res int64 = 0
	for i := 0; i < 3; i++ {
		if res == 0 {
			res = int64(input[i].Number)
			continue
		}
		res *= int64(input[i].Number)
	}
	return res
}

func getMap(numbers []int) (map[int]int, error) {
	result := make(map[int]int)
	for _, n := range numbers {
		mr, ok := result[n]
		if !ok {
			result[n] = 1
			continue
		}
		result[n] = mr + 1
	}
	return result, nil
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
