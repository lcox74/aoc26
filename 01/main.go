package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	fn "github.com/lcox74/aoc26/tools"
)

func main() {
	fmt.Printf("Day 01 [Dusty Shed]\n")
	inputs := fn.Input[int]("01/input.txt")

	// Convert array to a unique set with their respected counts.
	counts := fn.GetFreqs(inputs)

	// Sorting now to reduce code, though this wouldn't really be the most
	// efficient way of doing it. Just the lazy.
	keys := slices.SortedFunc(
		maps.Keys(counts),
		func(a, b int) int {
			return cmp.Compare(counts[b], counts[a])
		},
	)

	n := len(keys)
	part1 := fn.Fold(keys[:3], 1, fn.Mul)   // 3 Most Common
	part2 := fn.Fold(keys[n-3:], 1, fn.Mul) // 3 Least Common

	fn.Output(part1, part2)
}
