package main

import (
	"fmt"
)

const streetStr = "roygbv"

func main() {
	street, err := generateStreet(streetStr)
	if err != nil {
		panic(err)
	}
	fmt.Println("street: ", street)

	distance, err := calculateDistance(street, input)
	if err != nil {
		panic(err)
	}
	fmt.Println("distance: ", distance)
}

func countRunesInInput(input string) map[rune]int {
	result := make(map[rune]int)
	input = fmt.Sprintf("%s%s", string(streetStr[0]), input)

	for _, r := range input {
		res, ok := result[r]
		if !ok {
			result[r] = 1
			continue
		}
		result[r] = res + 1
	}

	return result
}
