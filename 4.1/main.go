package main

import (
	"fmt"

	"main/util"
)

func main() {
	total := 0
	for _, line := range util.ReadInputLines() {
		val := minInstructions(line)
		util.Debugf("%s => %d\n", line, val)
		total += val
	}

	fmt.Printf("%d\n", total)
}

func minInstructions(barcode string) int {
	for testLen := 1; testLen < len(barcode); testLen += 1 {
		if lengthIsValid(testLen, barcode) {
			return testLen
		}
	}

	return len(barcode)
}

func lengthIsValid(length int, barcode string) bool {
	barcodeAsRunes := []rune(barcode)

	proposedInstructions := barcodeAsRunes[:length]
	for rangeStart := length; rangeStart < len(barcodeAsRunes); rangeStart += length {
		testRange := barcodeAsRunes[rangeStart : rangeStart+length]

		for i, pr := range proposedInstructions {
			if rangeStart+i >= len(barcodeAsRunes) {
				// Went off the end of the string, treat all those as effectively ? and it passes
				break
			}

			tr := testRange[i]

			if pr == '?' {
				// If the proposed has a ?, then force it to a real instruction
				// If tr is also a ? then we just overwrite a ? with a ? which doesn't matter
				proposedInstructions[i] = tr
			} else if tr != '?' && pr != tr {
				return false
			}
		}
	}

	return true
}
