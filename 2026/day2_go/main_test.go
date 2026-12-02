package main

import (
	"fmt"
	"testing"
)

type testProgram struct {
	prog   string
	result int
}

var testingPrograms = []testProgram{
	{prog: "obbvb", result: 16},
	{prog: "roygbv", result: 11},
	{prog: "vbgyor", result: 30},
	{prog: "vvvvvv", result: 35},
}

func TestProgs(t *testing.T) {
	street, err := generateStreet(streetStr)
	if err != nil {
		t.Fatal("error generating street", err)
	}

	for _, tp := range testingPrograms {
		distance, err := calculateDistance(street, tp.prog)
		if err != nil {
			t.Fatal("error calculating distance", tp.prog, err)
		}
		if distance != tp.result {
			t.Fatal("result failed for test program:", tp.prog, "expected result:", tp.result, "got result:", distance)
		}
	}
}

var testingPart2Programs = []testProgram{
	{prog: "rybryb", result: 32},
}

func TestPrograsPart2(t *testing.T) {
	// street, err := generateStreet(streetStr)
	// if err != nil {
	// 	t.Fatal("error generating street", err)
	// }

	for _, tp := range testingPart2Programs {
		runes := countRunesInInput(tp.prog)
		fmt.Println("runes:", runes)
	}
}
