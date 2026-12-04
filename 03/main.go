package main

import (
	fn "github.com/lcox74/aoc26/tools"
)

type Step struct{ dx, dy int }

func tree(input []string, x, y int) bool {
	return y >= 0 && y < len(input) &&
		x >= 0 && x < len(input[0]) &&
		input[y][x] == '#'
}

// count loops through the input to check if there are squares defined by their
// edge step. The steps allows for rotated squares.
//
// A sqaure is defined by 4 points linked with equal sides. For a rotated
// square lets define the step/edge to be 2 across (dx) and 1 down (dy).
//
//	   A -_
//	  /   B
//	 |   /
//	C-_ |
//	   D
//
// A = x, y
// B = x+dx, y+dy
// C = x-dy, y+dx
// D = x+dx-dy, y+dy+dx
//
// For unrotated, you just set the dy to be 0.
func count(input []string, steps []Step) int {
	total := 0

	for y := range len(input) {
		for x := range len(input[y]) {

			// Check if we have a Tree to start the check
			if !tree(input, x, y) {
				continue
			}

			// Check all corners have a Tree
			total += fn.CountIf(steps, func(e Step) bool {
				return tree(input, x+e.dx, y+e.dy) &&
					tree(input, x-e.dy, y+e.dx) &&
					tree(input, x+e.dx-e.dy, y+e.dy+e.dx)
			})
		}
	}

	return total
}

func main() {
	input := fn.Input[string]("03/input.txt")

	height := len(input)

	// Pre-calc the steps for the square's edges in delta x and y.
	var steps []Step
	for dy := range height {
		for dx := 1; dx < height; dx++ {
			steps = append(steps, Step{dx, dy})
		}
	}

	// Remove vertical steps
	notRotated := fn.Filter(steps, func(e Step) bool { return e.dy == 0 })

	part1 := count(input, notRotated)
	part2 := count(input, steps)

	fn.Output(part1, part2)
}
