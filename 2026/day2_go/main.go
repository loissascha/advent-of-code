package main

import (
	"errors"
	"fmt"
	"slices"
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

func calculateDistance(street map[rune]pos, input string) (int, error) {

	input = fmt.Sprintf("%s%s", string(streetStr[0]), input)

	count := 0
	for i, r := range input {
		currentPos, exists := street[r]
		if !exists {
			return 0, errors.New("invalid position")
		}
		if len(input) > i+1 {
			nextR := input[i+1]
			distance, exists := currentPos.distanceToNext[rune(nextR)]
			if !exists {
				return 0, errors.New("invalid position (2)")
			}
			fmt.Println("from:", string(r), "to:", string(nextR), "distance:", distance)
			count += distance
		}
	}
	return count, nil
}

func getIndividiualRunes(input string) []rune {
	result := make([]rune, 0)
	for _, r := range input {
		i := slices.Index(result, r)
		if i != -1 {
			continue
		}
		result = append(result, r)
	}
	return result
}
