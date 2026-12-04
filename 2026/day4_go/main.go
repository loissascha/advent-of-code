package main

import "fmt"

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
	for i := 0; i < len(barcode); i++ {
		testStr := barcode[0:(i + 1)]
		fmt.Println("teststr:", testStr)
	}
	return 0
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
