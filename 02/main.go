package main

import (
	"cmp"
	"fmt"
	"slices"

	fn "github.com/lcox74/aoc26/tools"
)

var pos = map[byte]int{'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

// walk performs a continuous step around a the "roygbv" cycle folding each
// item using a Modulo with offset.
//
// ref: https://en.wikipedia.org/wiki/Modulo#Modulo_with_offset
func walk(input []byte) int {
	return fn.Fold(input, 0, func(acc int, i byte) int {
		return acc + ((pos[i]-acc%6+5)%6 + 1)
	})
}

func main() {
	fmt.Printf("Day 02 [Fulminating Farmland]\n")
	input := []byte(fn.Input[string]("02/input.txt")[0])

	input2 := slices.Clone(input)
	slices.SortFunc(input2, func(a, b byte) int {
		return cmp.Compare(pos[b], pos[a])
	})

	fn.Output(walk(input), walk(input2))
}
