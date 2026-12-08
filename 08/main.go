package main

import (
	"slices"
	"strings"

	fn "github.com/lcox74/aoc26/tools"
)

func main() {
	input := fn.Input[string]("08/input.txt")

	//input := []string{
	//	"Seed: abcde",
	//	"Password start: 60",
	//	"Password length: 8",
	//}

	seed := strings.Fields(input[0])[1]
	start := fn.Atoi(strings.Fields(input[1])[2])
	length := fn.Atoi(strings.Fields(input[2])[2])

	var sb strings.Builder
	sb.WriteString(seed)

	for i := 0; sb.Len() < start+length; i++ {
		part := []byte(sb.String()[i : i+i+1])
		slices.Reverse(part)
		sb.WriteString(string(part))
	}

	part1, part2 := sb.String()[start-1:start+length-1], ""
	fn.Output(part1, part2)
}
