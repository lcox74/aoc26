// Package tools provides small tooling functions that are oftenly reused in
// aoc challenges
package tools

import "fmt"

func Output(part1, part2 any) {
	fmt.Printf("\tpart 1: %v\n\tpart 2: %v", part1, part2)
}
