package main

import (
	"fmt"
	"iter"
	"strconv"
	"strings"

	fn "github.com/lcox74/aoc26/tools"
)

type Mod int

const (
	Append Mod = iota
	Multiply
	Divide
	Replace
	Octal
	Backspace
)

type Token struct {
	Value    int
	Modifier Mod
	rep      int
}

func NewToken(tok string) *Token {
	if tok[0] != '[' || tok[len(tok)-1] != ']' {
		return nil
	}

	tok = tok[1 : len(tok)-1]

	switch {
	case tok == "oct":
		return &Token{Modifier: Octal}

	case tok == "bksp":
		return &Token{Modifier: Backspace}

	case tok[0] == '*', tok[0] == '/':
		val, _ := strconv.Atoi(tok[1:])
		if tok[0] == '*' {
			return &Token{Value: val, Modifier: Multiply}
		}
		return &Token{Value: val, Modifier: Divide}
	default:
		left, right, cut := strings.Cut(tok, "->")
		val, _ := strconv.Atoi(left)
		if cut {
			val2, _ := strconv.Atoi(right)
			return &Token{Value: val, Modifier: Replace, rep: val2}

		}
		return &Token{Value: val, Modifier: Append}
	}
}

func (t *Token) Apply(val int) int {
	switch t.Modifier {
	case Append:
		return (val * 10) + t.Value
	case Multiply:
		return val * t.Value
	case Divide:
		return val / t.Value
	case Replace:
		str := strings.ReplaceAll(fmt.Sprintf("%d", val), fmt.Sprintf("%d", t.Value), fmt.Sprintf("%d", t.rep))
		nval, _ := strconv.Atoi(str)
		return nval
	case Octal:
		oct := fmt.Sprintf("%o", val)
		nval, _ := strconv.Atoi(oct)
		return nval
	case Backspace:
		return val / 10
	}

	return val
}

func Sequences(items []*Token) iter.Seq[[]*Token] {
	return func(yield func([]*Token) bool) {
		buf := make([]*Token, 0, 3)

		var rec func() bool
		rec = func() bool {
			k := len(buf)

			if k >= 1 && !yield(buf) {
				return false
			}

			// Cap the size
			if k == 3 {
				return true
			}

			// Add the next item
			for _, it := range items {
				buf = append(buf, it)
				if !rec() {
					return false
				}

				buf = buf[:k]
			}
			return true
		}

		// Build a sequence
		rec()
	}
}

func main() {
	input := fn.Input[string]("05/input.txt")[0]
	//input := "[9] [*9] [/2] [1->9] [oct] [bksp]"

	toks := make([]*Token, 0)
	for t := range strings.SplitSeq(input, " ") {
		toks = append(toks, NewToken(t))
	}

	uniques := map[int]bool{0: true}
	for perm := range Sequences(toks) {

		val := 0
		for _, t := range perm {
			val = t.Apply(val)
		}

		uniques[val] = true
	}

	part1 := 0
	for k := range uniques {
		part1 += k
	}

	part2 := 0

	fn.Output(part1, part2)
}
