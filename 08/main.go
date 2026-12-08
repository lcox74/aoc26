package main

import (
	"math"
	"strings"

	fn "github.com/lcox74/aoc26/tools"
)

// getIndex tracks password position (p) through the copy/reverse steps until
// we get to its real positional index in the seed.
func getIndex(seed string, p int) int {
	sl := len(seed)

	for p >= sl {
		// Get how far past the seed (p) is.
		offset := p - sl

		// Find the step block (n)
		n := int((1 + math.Sqrt(float64(1+8*offset))) / 2)

		// Find the position of (p) in step block (n)
		k := offset - n*(n-1)/2
		p = 2*n - 2 - k
	}
	return p
}

func main() {
	input := fn.Input[string]("08/input.txt")

	seed := strings.Fields(input[0])[1]
	start := fn.Atoi(strings.Fields(input[1])[2])
	length := fn.Atoi(strings.Fields(input[2])[2])

	password := func(seed string, start, length int) string {
		var sb strings.Builder

		for p := range length {
			sb.WriteByte(seed[getIndex(seed, p+(start-1))])
		}

		return sb.String()
	}

	part1 := password(seed, start, length)
	part2 := password(seed, start+100000000000000, length)

	fn.Output(part1, part2)
}
