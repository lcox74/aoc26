package main

import (
	"fmt"
	"math"
	"strings"

	fn "github.com/lcox74/aoc26/tools"
)

const instructions = "roygbv"

func check(pattern, barcode string) bool {
	if pattern == "" {
		return false
	}

	n := len(pattern)
	for i := range barcode {
		if barcode[i] == '?' {
			continue
		}

		if barcode[i] != pattern[i%n] {
			return false
		}
	}

	return true
}

func build(pattern, barcode string) int {
	fmt.Println(pattern)
	if check(pattern, barcode) {
		fmt.Printf("%s -> %s\n", pattern, barcode)
		return len(pattern)
	}

	if len(pattern) > len(barcode) {
		return 0
	}

	m := math.MaxInt
	for _, i := range instructions {
		if barcode[len(pattern)] != byte(i) && barcode[len(pattern)] != '?' {
			continue
		}

		n := build(pattern+string(i), barcode)
		if n < m && n != 0 {
			m = n
		}
	}

	return m
}

func main() {
	//	input := fn.Input[string]("04/input.txt")

	/*
		input := []string{
			"rgbrgbrgbr",
			"?rv",
			"o??v???y",
			"??bg?v??",
			"??b?????",
			"???",
		}
	*/
	input := []string{
		"rro??",
		"?g",
		"?g???",
		"??r?????",
		"??g?",
		"??",
		"yy?v?o",
		"???v",
		"b?g??",
		"?y??v?or",
		"????r?o",
		"??",
		"?????",
		"?r??v?r",
	}

	part1 := fn.Fold(fn.Map(input, func(a string) int { return build("", a) }), 0, fn.Add)
	part2 := build("", strings.Join(input, ""))

	fn.Output(part1, part2)
}
