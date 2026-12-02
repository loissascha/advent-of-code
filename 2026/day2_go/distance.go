package main

import (
	"errors"
	"fmt"
)

func getDistanceTo(start rune, end rune, street map[rune]pos) (int, error) {
	startPos, ok := street[start]
	if !ok {
		return 0, errors.New("start pos not found")
	}
	distance, ok := startPos.distanceToNext[end]
	if !ok {
		return 0, errors.New("end pos link not found")
	}
	return distance, nil
}

func calculateDistance(street map[rune]pos, input string, fixInput bool) (int, error) {
	if fixInput {
		input = fmt.Sprintf("%s%s", string(streetStr[0]), input)
	}
	count := 0
	for i, r := range input {
		if len(input) > i+1 {
			next := input[i+1]
			distance, err := getDistanceTo(r, rune(next), street)
			if err != nil {
				return 0, err
			}
			count += distance
		}
	}
	return count, nil
}
