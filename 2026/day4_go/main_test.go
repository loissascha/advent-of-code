package main

import (
	"testing"
)

func TestBarcodeRGBRGBRGB(t *testing.T) {
	barcode := "rgbrgbrgbr"
	expected := 3
	count := countInstructionsForBarcode(barcode)
	if count != expected {
		t.Fatal("Count is wrong. Got:", count, "expected:", expected)
	}
}

type replacePosTest struct {
	original        string
	expected        string
	replacePosition int
	replaceWith     rune
}

var replacePosTests = []replacePosTest{
	{original: "?rv", expected: "vrv", replacePosition: 0, replaceWith: 'v'},
	{original: "v?v", expected: "vrv", replacePosition: 1, replaceWith: 'r'},
}

func TestReplacePosition(t *testing.T) {
	for _, row := range replacePosTests {
		result := replacePositionWith(row.original, row.replacePosition, row.replaceWith)
		if result != row.expected {
			t.Fatal("Failed to replace barcode. Result:", result, "expected:", row.expected)
		}
	}
}

type barcodeTest struct {
	input         string
	expectedCount int
}

var barcodeTests = []barcodeTest{
	{input: "rgbrgbrgbr", expectedCount: 3},
	{input: "?rv", expectedCount: 2},
	{input: "o??v???y", expectedCount: 5},
	{input: "??bg?v??", expectedCount: 4},
	{input: "??b?????", expectedCount: 1},
	{input: "???", expectedCount: 1},
}

func TestBarcodesWithIssues(t *testing.T) {
	combinedCount := 0
	for _, row := range barcodeTests {
		count := countInstructionsForBarcode(row.input)
		if count != row.expectedCount {
			t.Error("Count is wrong. Input:", row.input, "got:", count, "expected:", row.expectedCount)
		}
		combinedCount += count
	}

	if combinedCount != 16 {
		t.Fatal("combined count is wrong.. got:", combinedCount, "expected: 16")
	}
}

// func TestLongBarcode(t *testing.T) {
// 	input := "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r"
// 	expectedCount := 16
// 	count := countInstructionsForBarcode(input)
//
// 	if count != expectedCount {
// 		t.Fatal("long barcode expected:", expectedCount, "got:", count)
// 	}
// }

func TestNewApproach(t *testing.T) {
	combinedCount := 0
	for _, row := range barcodeTests {
		count := columnize(row.input)
		if count != row.expectedCount {
			t.Error("Count is wrong. Input:", row.input, "got:", count, "expected:", row.expectedCount)
		}
		combinedCount += count
	}
	if combinedCount != 16 {
		t.Fatal("combined count is wrong.. got:", combinedCount, "expected: 16")
	}
}
