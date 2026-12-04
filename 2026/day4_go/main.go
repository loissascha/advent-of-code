package main

import "fmt"

func main() {

}

func countInstructionsForBarcode(barcode string) int {
	for i := 0; i < len(barcode); i++ {
		testStr := barcode[0:(i + 1)]
		fmt.Println("teststr:", testStr)
	}
	return 0
}
