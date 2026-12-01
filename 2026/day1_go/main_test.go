package main

import (
	"fmt"
	"testing"
)

const testInput = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestTestInput(t *testing.T) {
	numbers, err := readLines(testInput)
	if err != nil {
		t.Fatalf("Error reading lines: %s", err.Error())
	}

	fmt.Println("numbers: ", numbers)

	m, err := getMap(numbers)
	if err != nil {
		t.Fatalf("failed to get Map: %s", err.Error())
	}

	fmt.Println("map: ", m)

	numbs := getNumbs(m)

	fmt.Println("numbs: ", numbs)

	sortNumbsByHighest(numbs)

	fmt.Println("sorted: ", numbs)

	result := multiplyTop3(numbs)

	fmt.Println("final result: ", result)

}
