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

	return result
}
