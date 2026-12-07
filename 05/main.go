package main

import (
	"strconv"
	"strings"

	fn "github.com/lcox74/aoc26/tools"
)

// Op performs the operation to transform the current display value into a
// new one.
type Op func(int) int

// ParseOp turns a button label like "[*9]" or "[1->9]" into its operation.
// This is a much better way of handling the each token as we don't need to
// completely tokenise and lex the program.
func ParseOp(tok string) Op {
	tok = strings.TrimSuffix(strings.TrimPrefix(tok, "["), "]")

	// Lazy Ascii to Int
	atoi := func(s string) int { return fn.Must(strconv.Atoi(s)) }

	switch {
	// [oct]
	case tok == "oct":
		return func(v int) int { return atoi(strconv.FormatInt(int64(v), 8)) }

	// [bksp]
	case tok == "bksp":
		return func(v int) int { return v / 10 }

	// [*v]
	case tok[0] == '*':
		n := atoi(tok[1:])
		return func(v int) int { return v * n }

	// [/v]
	case tok[0] == '/':
		n := atoi(tok[1:])
		return func(v int) int { return v / n }
	}

	if from, to, ok := strings.Cut(tok, "->"); ok {
		// [a->b]
		return func(v int) int {
			return atoi(strings.ReplaceAll(strconv.Itoa(v), from, to))
		}
	}

	// [v]
	n := atoi(tok)
	return func(v int) int { return v*10 + n }
}

// Reachable returns every value that can be shown on the display at most
// three button prcesses from the ops list.
func Reachable(ops []Op, length int) map[int]bool {
	uniques := map[int]bool{0: true}
	seq := []int{0}

	// Continue `length` times or continue while there are items in the `seq`
	// sequence when `length` is -1
	for p := 0; len(seq) > 0 && (length < 0 || p < length); p++ {
		next := make([]int, 0, len(seq)*len(ops))

		// Check for each permutation in the sequence
		for _, v := range seq {
			for _, op := range ops {
				// Check if the value has already been calculated, we only
				// want to add a given operation set once

				nv := op(v)

				// Skip anything that exceeds the 4 digit display limit
				if nv > 9999 {
					continue
				}

				if !uniques[nv] {
					uniques[nv] = true
					next = append(next, nv)
				}
			}
		}

		seq = next
	}

	return uniques
}

func main() {
	input := fn.Input[string]("05/input.txt")[0]
	//input := "[9] [*9] [/2] [1->9] [oct] [bksp]"

	ops := fn.Map(strings.Fields(input), ParseOp)

	part1 := 0
	for v := range Reachable(ops, 3) {
		part1 += v
	}

	part2 := 0
	for v := range Reachable(ops, -1) {
		part2 += v
	}

	fn.Output(part1, part2)
}
