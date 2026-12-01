package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/lcox74/aoc26/tools"
)

func main() {
	fmt.Printf("Day 01 [Dusty Shed]\n")
	inputs := tools.GetInput[int]("01/input.txt")

	// Convert array to a unique set with their respected counts.
	counts := make(map[int]int)
	for _, i := range inputs {
		counts[i]++
	}

	// Sorting now to reduce code, though this wouldn't really be the most
	// efficient way of doing it. Just the lazy.
	keys := slices.SortedFunc(
		maps.Keys(counts),
		func(a, b int) int {
			return cmp.Compare(counts[b], counts[a])
		},
	)

	n := len(keys)
	part1 := keys[0] * keys[1] * keys[2]       // 3 Most Common
	part2 := keys[n-1] * keys[n-2] * keys[n-3] // 3 Lest Common

	tools.Output(part1, part2)
}
