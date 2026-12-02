package main

import (
	"fmt"
	"slices"
)

func main() {
	street := generateStreet("roygbv")
	fmt.Println("street: ", street)
}

type pos struct {
	distanceToNext map[rune]int
}

func generateStreet(section string) map[rune]pos {
	result := make(map[rune]pos)

	street := getSectionSlice(section)

	for i1, r := range street {
		p := pos{
			distanceToNext: make(map[rune]int),
		}
		for _, r2 := range street {
			// starting from this (i1) position -> go through the section and try to find it
			// if not found start from 0 and keep the count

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
			found = true
		}
		result[r] = p
	}

	return result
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
