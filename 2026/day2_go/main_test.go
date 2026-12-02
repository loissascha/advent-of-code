package main

import (
	"fmt"
	"testing"
)

type testProgram struct {
	prog     string
	expected string
	result   int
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
		distance, err := calculateDistance(street, tp.prog, true)
		if err != nil {
			t.Fatal("error calculating distance", tp.prog, err)
		}
		if distance != tp.result {
			t.Fatal("result failed for test program:", tp.prog, "expected result:", tp.result, "got result:", distance)
		}
	}
}

var testingPart2Programs = []testProgram{
	{prog: "rybryb", expected: "rrrbbyy", result: 32},
	{prog: "vrvbvg", expected: "rrvvvbg", result: 33},
	{prog: "groovyyoyo", expected: "rrvgyyyoooo", result: 55},
}

func TestPrograsPart2(t *testing.T) {
	street, err := generateStreet(streetStr)
	if err != nil {
		t.Fatal("error generating street", err)
	}

	for _, tp := range testingPart2Programs {
		runes := countRunesInInput(tp.prog)
		fmt.Println("runes:", runes)
		rearranged, err := rearrangeInput(tp.prog, street, true)
		if err != nil {
			t.Fatal("error rearranging inputs", err)
		}
		fmt.Println("rearranged:", rearranged)
		if rearranged != tp.expected {
			t.Fatal("expected did not match", tp.prog, rearranged, tp.expected)
		}
		dist, err := calculateDistance(street, rearranged, false)
		if err != nil {
			t.Fatal("failed to calcualte distance", err)
		}
		fmt.Println("distance", dist)
		if dist != tp.result {
			t.Fatal("expected distance does not match. Got:", dist, "expected:", tp.result, "prog:", tp.prog)
		}
	}
}
