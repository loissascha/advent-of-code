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

	squares := countSquaresSimple(string(input))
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

			for dist := 1; dist < row.Length-x; dist++ {
				rotation := 0
				for rotation < dist {
					x2 := x + dist - rotation
					y2 := y + rotation

					// x3 := x - rotation
					// y3 := x + dist - rotation
					//
					// y4 := y3 + rotation
					// x4 := x2 - rotation

					x3 := x + rotation - dist
					y3 := y + dist

					x4 := x2 + rotation - dist
					y4 := y2 + dist

					if isTree(y, x, treeMap) && isTree(y2, x2, treeMap) && isTree(y3, x3, treeMap) && isTree(y4, x4, treeMap) {
						fmt.Printf("d: %d, r: %d, found square. x1/y1: %d/%d x2/y2: %d/%d x3/y3: %d/%d x4/y4: %d/%d \n", dist, rotation, x, y, x2, y2, x3, y3, x4, y4)
						count++
					}

					rotation++
				}
			}
		}
	}

	return count
}

func countSquaresSimple(input string) int {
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
						fmt.Println("found square with x:", x, "x2:", x2, "y:", y, "y2:", y2)
						// drawSquare(x, x2, y, y2, row.Length)
						count++
					}
				}
			}
		}
	}

	return count
}

func drawSquare(x1, x2, y1, y2, length int) {
	height := (y2 - y1) + 1

	for i := range height {
		y := y1 + i
		for x := range length {
			if (x == x1 || x == x2) && (y == y1 || y == y2) {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Print("\n")
	}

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
