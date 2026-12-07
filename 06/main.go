package main

import (
	"strconv"
	"strings"

	fn "github.com/lcox74/aoc26/tools"
)

func main() {
	input := fn.Input[string]("06/input.txt")
	//input := []string{
	//	"7-8",
	//	"6-9,8",
	//	"1-4,6",
	//	"5-7,6,2",
	//	"9-2,4",
	//	"3-1",
	//	"8-3",
	//}

	grid := make(map[string]map[string]bool)
	for _, light := range input {
		id, neighbours, _ := strings.Cut(light, "-")
		neighs := strings.Split(neighbours, ",")

		if _, ok := grid[id]; !ok {
			grid[id] = make(map[string]bool)
		}

		for _, n := range neighs {
			grid[id][n] = true

			if _, ok := grid[n]; !ok {
				grid[n] = make(map[string]bool)
			}
			grid[n][id] = true
		}
	}

	// Peel off the outer ring until only the middle remains
	for len(grid) > 1 {
		// Find the whole outer ring, this is the one that has either
		//    2 Adjacent Lights (Corner)
		//	  3 Adjacent Lights (Edge)
		var ring []string
		for id, neighs := range grid {
			if len(neighs) < 4 {
				ring = append(ring, id)
			}
		}

		// Delete edge ring from the grid
		for _, id := range ring {
			for n := range grid[id] {
				delete(grid[n], id)
			}
			delete(grid, id)
		}
	}

	part1 := 0
	for id := range grid {
		part1 = fn.Must(strconv.Atoi(id))
	}

	part2 := 0

	fn.Output(part1, part2)
}
