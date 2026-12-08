package main

import (
	"strings"

	fn "github.com/lcox74/aoc26/tools"
)

// consolidate returns the length of the pattern that is the shortest
// repeatable code that can create the inputted barcode.
func consolidate(barcode string) int {
	codes := make([]byte, len(barcode))

	check := func(barcode string, code []byte) bool {
		code = fn.Map(code, func(_ byte) byte { return '?' })

		for i := range len(barcode) {

			// Check if wildcard
			c := barcode[i]
			if c == '?' {
				continue
			}

			// Get the current code position to check if matching the barcode
			j := i % len(code)
			if code[j] == '?' {
				code[j] = c
			} else if code[j] != c {
				return false
			}
		}

		return true
	}

	for p := range barcode {
		if check(barcode, codes[:p+1]) {
			return p + 1
		}
	}

	return len(barcode)
}

func main() {
	input := fn.Input[string]("04/input.txt")

	part1 := fn.Fold(fn.Map(input, consolidate), 0, fn.Add)
	part2 := consolidate(strings.Join(input, ""))

	fn.Output(part1, part2)
}
