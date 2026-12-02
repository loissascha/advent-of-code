package main

import (
	"errors"
	"fmt"
)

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
