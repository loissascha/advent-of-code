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
	Length        int
	TreePositions []int
}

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

			for x2 := 0; x2 < row.Length; x2++ {
				// only check to the right
				if x2 <= x {
					continue
				}

				diff := x2 - x

				// straight square (from part 1)
				if isTree(y, x2, treeMap) {
					y2 := y + diff
					if isTree(y2, x, treeMap) && isTree(y2, x2, treeMap) {
						// fmt.Println("found square with x:", x, "x2:", x2, "y:", y, "y2:", y2)
						count++
					}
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
			Length:        len(line),
		}

		for x, r := range line {
			if r == '#' {
				row.TreePositions = append(row.TreePositions, x)
			}
		}
		// fmt.Println("adding y:", y)
		treeRows[y] = row
	}
	return treeRows
}
