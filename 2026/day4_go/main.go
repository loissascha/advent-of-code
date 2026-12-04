package main

import (
	"fmt"
	"strings"
)

func main() {

}

func countInstructionsForBarcode(barcode string) int {

	// barcodes without ? can return early
	if !hasQuestionMarks(barcode) {
		return findLowestCount(barcode)
	}

	colors := extractColorsFromBarcode(barcode)
	if len(colors) == 0 { // if only ????? then it's just one instruction
		return 1
	}

	// test all possible barcode combinations

	return 0
}

func findLowestCount(barcode string) int {
	lowestCount := -1
	for i := 0; i < len(barcode); i++ {
		testStr := barcode[0:(i + 1)]
		fmt.Println("teststr:", testStr)
		if doesRepeatInBarcode(testStr, barcode) {
			fmt.Println("FOUND!!")
			count := len(testStr)
			if lowestCount == -1 {
				lowestCount = count
			}
			if count < lowestCount {
				lowestCount = count
			}
		}
	}
	fmt.Println("lowest count:", lowestCount)
	return lowestCount
}

func doesRepeatInBarcode(chunk, barcode string) bool {
	fmt.Println("does repeat in barcode starting. chunk:", chunk, "barcode:", barcode)
	sb := strings.Builder{}
	for i := 0; i < len(barcode); i++ {
		idx := i % len(chunk)
		fmt.Println("idx:", idx, "i:", i)
		sb.WriteByte(chunk[idx])
	}
	if sb.String() == barcode {
		return true
	}
	return false
}

func replacePositionWith(barcode string, position int, new rune) string {
	barcode = barcode[:position] + string(new) + barcode[position+1:]
	return barcode
}

func hasQuestionMarks(barcode string) bool {
	for _, r := range barcode {
		if r == '?' {
			return true
		}
	}
	return false
}

func extractColorsFromBarcode(barcode string) []rune {
	result := []rune{}
	for _, r := range barcode {
		if r != '?' {
			result = append(result, r)
		}
	}
	return result
}
