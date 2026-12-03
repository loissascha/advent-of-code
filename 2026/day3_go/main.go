package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	squares := countSquares(string(input))
	fmt.Println("final count:", squares)
}

type Row struct {
	TreePositions []int
}

// #...#
// .....
// .....
// .....
// #...#
func countSquares(input string) int {
	input = strings.TrimSpace(input)

	treeMap := mapTreesNew(input)
	fmt.Println("mapped to:", treeMap)

	count := 0

	for y, row := range treeMap {
		if len(row.TreePositions) <= 1 {
			continue
		}

		for i, x := range row.TreePositions {

			// there are no more trees after this one
			if len(row.TreePositions) <= i+1 {
				continue
			}

			// check from this one all the others that are coming after for squares
			for n := i + 1; n < len(row.TreePositions); n++ {
				x2 := row.TreePositions[n]
				diff := x2 - x
				fmt.Println("comparing x:", x, "to x2:", x2, "on y:", y, "diff:", diff)

				requiredY := y + diff
				if isTree(requiredY, x, treeMap) && isTree(requiredY, x2, treeMap) {
					fmt.Println("found square with x:", x, "x2:", x2, "y:", y, "y2:", requiredY)
					count++
				}
			}

		}
	}

	return count
}

func isTree(iy, ix int, m map[int]Row) bool {
	row, found := m[iy]
	if !found {
		return false
	}
	for _, x := range row.TreePositions {
		if x == ix {
			return true
		}
	}
	return false
}

func mapTreesNew(input string) map[int]Row {
	lines := strings.Split(input, "\n")
	treeRows := make(map[int]Row, len(lines))
	for y, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		row := Row{
			TreePositions: []int{},
		}

		for x, r := range line {
			if r == '#' {
				row.TreePositions = append(row.TreePositions, x)
			}
		}
		fmt.Println("adding y:", y)
		treeRows[y] = row
	}
	return treeRows
}

func mapTrees(input string) map[int]map[int]bool {
	lines := strings.Split(input, "\n")
	treeRows := make(map[int]map[int]bool, len(lines))
	for y, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		treeLine := make(map[int]bool, len(line))
		for x, r := range line {
			treeLine[x] = r == '#'
		}

		treeRows[y] = treeLine
	}
	return treeRows
}
