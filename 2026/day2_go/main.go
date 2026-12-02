package main

import (
	"errors"
	"fmt"
	"slices"
)

func main() {
	street, err := generateStreet("roygbv")
	if err != nil {
		panic(err)
	}
	fmt.Println("street: ", street)
}

type pos struct {
	distanceToNext map[rune]int
}

func generateStreet(section string) (map[rune]pos, error) {
	result := make(map[rune]pos)

	street := getSectionSlice(section)

	// TODO: make this more pretty
	for i1, r := range street {
		p := pos{
			distanceToNext: make(map[rune]int),
		}
		for _, r2 := range street {
			_, exists := p.distanceToNext[r2]
			if exists {
				return nil, errors.New("this should not be possible??")
			}

			found := false
			count := 1
			for i := i1 + 1; i < len(street); i++ {
				n := street[i]
				if n == r2 {
					p.distanceToNext[r2] = count
					found = true
					break
				}
				count++
			}
			if found {
				continue
			}
			for i := 0; i < i1; i++ {
				n := street[i]
				if n == r2 {
					p.distanceToNext[r2] = count
					found = true
					break
				}
				count++
			}
			if found {
				continue
			}
			p.distanceToNext[r2] = len(street)
		}
		result[r] = p
	}

	return result, nil
}

func getSectionSlice(input string) []rune {
	result := make([]rune, 0)
	for _, r := range input {
		result = append(result, r)
	}
	return result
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
