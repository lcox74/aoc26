package main

import (
	fn "github.com/lcox74/aoc26/tools"
)

const Tree = '#'

func main() {
	input := fn.Input[string]("03/input.txt")

	n := len(input)
	hasTree := func(x, y int) bool {
		return y >= 0 && y < n && x >= 0 && x < len(input[y]) && input[y][x] == Tree
	}

	part1, part2 := 0, 0

	for y := range n {
		for x := range len(input[y]) {
			if !hasTree(x, y) {
				continue
			}

			// Check each edge step deltas
			for dy := range n {
				for dx := 1; dx < n; dx++ {
					if hasTree(x+dx, y+dy) && hasTree(x-dy, y+dx) && hasTree(x+dx-dy, y+dy+dx) {
						// check un-rotated
						if dy == 0 {
							part1++
						}

						part2++
					}
				}
			}
		}
	}

	fn.Output(part1, part2)
}
