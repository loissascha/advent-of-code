package main

import (
	"errors"
	"fmt"
	"strings"
)

const streetStr = "roygbv"

func main() {
	street, err := generateStreet(streetStr)
	if err != nil {
		panic(err)
	}
	fmt.Println("street: ", street)

	part1(street)

	part2(street)
}

func part2(street map[rune]pos) {
	rearranged, err := rearrangeInput(fixInput(input, street), street)
	if err != nil {
		panic(err)
	}
	fmt.Println("rearranged:", rearranged)
	dist, err := calculateDistance(street, rearranged)
	if err != nil {
		panic(err)
	}
	fmt.Println("part2 result:", dist)
}

func part1(street map[rune]pos) {
	distance, err := calculateDistance(street, fixInput(input, street))
	if err != nil {
		panic(err)
	}
	fmt.Println("part1 result: ", distance)
}

func fixInput(input string, street map[rune]pos) string {
	return fmt.Sprintf("%s%s", string(streetStr[0]), input)
}

func rearrangeInput(input string, street map[rune]pos) (string, error) {
	sb := strings.Builder{}

	next := ""
	var err error
	for input != "" {
		fmt.Println("next input:", input)
		next, input, err = findNext(next, input, street)
		fmt.Println("found longest distance to:", next)
		if err != nil {
			return "", err
		}
		sb.WriteString(next)
	}

	return sb.String(), nil
}

func findNext(current string, input string, street map[rune]pos) (string, string, error) {
	if current == "" {
		next := input[0]
		input = input[1:]
		return string(next), input, nil
	}
	if len(current) != 1 {
		return "", "", errors.New("current needs len 1")
	}
	if len(input) == 0 {
		return "", "", errors.New("input is empty")
	}
	longestDistance := 0
	longestIndex := -1
	var longestRune rune
	for i, r := range input {
		distance, err := getDistanceTo(rune(current[0]), r, street)
		if err != nil {
			return "", "", err
		}
		if distance > longestDistance {
			longestDistance = distance
			longestIndex = i
			longestRune = r
		}
	}
	if longestIndex == -1 {
		return "", "", errors.New("not found anything")
	}

	// remove the one that's found from the input string
	input = input[0:longestIndex] + input[longestIndex+1:]

	return string(longestRune), input, nil
}
