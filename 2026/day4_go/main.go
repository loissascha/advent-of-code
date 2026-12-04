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

	inputStr := string(input)
	fmt.Println("input:", inputStr)

	// part1(inputStr)
	part1New(inputStr)

	part2(inputStr)
}

func part2(inputStr string) {
	inputStr = strings.ReplaceAll(inputStr, "\n", "")
	fmt.Println("new barcode:", inputStr)

	count := columnize(inputStr)
	fmt.Println("final count:", count)
}

func part1(inputStr string) {
	combinedCount := 0

	lines := strings.Split(inputStr, "\n")
	fmt.Println("lines:", lines)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		count := countInstructionsForBarcode(line)
		combinedCount += count
	}

	fmt.Println("(part 1): combined count:", combinedCount)
}

func part1New(inputStr string) {
	combinedCount := 0

	lines := strings.Split(inputStr, "\n")
	fmt.Println("lines:", lines)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		count := columnize(line)
		combinedCount += count
	}

	fmt.Println("(part 1): combined count new:", combinedCount)
}

type col struct {
	contents []string
}

func columnize(barcode string) int {
	columns := 1
	for {
		cols := make([]col, columns)

		failed := false
		for i, r := range barcode {
			idx := i % columns
			if fitsInputInColumn(r, cols[idx].contents) {
				cols[idx].contents = append(cols[idx].contents, string(r))
			} else {
				// next approach!
				fmt.Println("doesnt fit in", cols[idx].contents, "input:", string(r))
				failed = true
				break
			}
		}

		if failed {
			columns++
			continue
		}

		fmt.Println("columns:", columns, "cols:", cols)
		break
	}
	return columns
}

func fitsInputInColumn(input rune, col []string) bool {
	if input == '?' {
		return true
	}
	for _, s := range col {
		if s == "?" {
			continue
		}
		if s != string(input) {
			return false
		}
	}
	return true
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

	results := []string{}
	recursiveReplaceQuestionMarks(barcode, colors, &results)

	lowestCount := -1
	for _, r := range results {
		fmt.Println("testable barcode:", r)
		count := findLowestCount(r)
		if lowestCount == -1 {
			lowestCount = count
		}
		if count < lowestCount {
			lowestCount = count
		}
	}

	return lowestCount
}

func recursiveReplaceQuestionMarks(barcode string, colors []rune, results *[]string) {
	if hasQuestionMarks(barcode) {
		idx := strings.Index(barcode, "?")
		for _, c := range colors {
			b := replacePositionWith(barcode, idx, c)
			recursiveReplaceQuestionMarks(b, colors, results)
		}
	} else {
		fmt.Println("new result:", barcode)
		*results = append(*results, barcode)
	}
}

func findLowestCount(barcode string) int {
	lowestCount := -1
	for i := 0; i < len(barcode); i++ {
		testStr := barcode[0:(i + 1)]
		if doesRepeatInBarcode(testStr, barcode) {
			count := len(testStr)
			if lowestCount == -1 {
				lowestCount = count
			}
			if count < lowestCount {
				lowestCount = count
			}
		}
	}
	return lowestCount
}

func doesRepeatInBarcode(chunk, barcode string) bool {
	sb := strings.Builder{}
	for i := 0; i < len(barcode); i++ {
		idx := i % len(chunk)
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
