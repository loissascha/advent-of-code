package main

import (
	"fmt"
	"testing"
)

func TestCase1(t *testing.T) {
	input := `
#...#
.....
.....
.....
#...#
	`
	expectedCount := 1

	count := countSquaresSimple(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func TestCase2(t *testing.T) {
	input := `
.#..#
.....
.....
.#..#
.....
	`
	expectedCount := 1

	count := countSquaresSimple(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func TestCase3(t *testing.T) {
	input := `
.....
.....
.##..
.##..
.....
	`
	expectedCount := 1

	count := countSquaresSimple(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func TestCase4(t *testing.T) {
	input := `
#.###
.##.#
##.##
.#.#.
.##.#
	`
	expectedCount := 1

	count := countSquaresSimple(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func TestCase5(t *testing.T) {
	input := `
#..#
.##.
.##.
#..#
	`
	expectedCount := 2

	count := countSquaresSimple(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func TestCase6(t *testing.T) {
	input := `
#...#
.....
..#.#
.....
#.#.#
	`
	expectedCount := 2

	count := countSquaresSimple(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func TestCase7(t *testing.T) {
	input := `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
	`
	expectedCount := 2

	count := countSquaresSimple(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func TestCase8(t *testing.T) {
	input := `
.##..
.##.#
.....
#.##.
..##.
	`
	expectedCount := 2

	count := countSquaresSimple(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func Test5Squares(t *testing.T) {
	input := `
#.#.#
.....
#.#.#
.....
#.#.#
	`
	expectedCount := 5

	count := countSquaresSimple(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func Test30Squares(t *testing.T) {
	input := `
#####
#####
#####
#####
#####
	`
	expectedCount := 30

	count := countSquaresSimple(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func Test1SquaresWithRotation(t *testing.T) {
	input := `
#...#
.....
.....
.....
#...#
	`
	expectedCount := 1

	count := countSquares(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func Test2SquaresWithRotation(t *testing.T) {
	input := `
.#...
....#
.....
#....
...#.
	`
	expectedCount := 1

	count := countSquares(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func Test3SquaresWithRotation(t *testing.T) {
	input := `
..#..
.....
#...#
.....
..#..
	`
	expectedCount := 1

	count := countSquares(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func Test4SquaresWithRotation(t *testing.T) {
	input := `
....#..
.......
#......
.......
......#
.......
..#....
	`
	expectedCount := 1

	count := countSquares(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func Test6SquaresWithRotation(t *testing.T) {
	input := `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
	`
	expectedCount := 6

	count := countSquares(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func Test7SquaresWithRotation(t *testing.T) {
	input := `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
	`
	expectedCount := 6

	count := countSquares(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func Test8SquaresWithRotation(t *testing.T) {
	input := `
#.###
.##.#
##.##
.#.#.
.##.#
	`
	expectedCount := 5

	count := countSquares(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}

func Test9SquaresWithRotation(t *testing.T) {
	input := `
#######
#######
#######
#######
#######
#######
#######
	`
	expectedCount := 196

	count := countSquares(input)
	fmt.Println("final count:", count)

	if count != expectedCount {
		t.Fatal("wrong count:", count, "expected:", expectedCount)
	}
}
