package main

import "testing"

func TestBarcodeRGBRGBRGB(t *testing.T) {
	barcode := "rgbrgbrgbr"
	expected := 3
	count := countInstructionsForBarcode(barcode)
	if count != expected {
		t.Fatal("Count is wrong. Got:", count, "expected:", expected)
	}
}
