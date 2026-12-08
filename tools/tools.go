// Package tools provides small tooling functions that are oftenly reused in
// aoc challenges
package tools

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Atoi provides a lazy Ascii to Int and panic on failure
func Atoi(s string) int { return Must(strconv.Atoi(s)) }

func Output(part1, part2 any) {
	fmt.Printf("\tpart 1: %v\n\tpart 2: %v", part1, part2)
}

func Input[T int | string](path string) []T {
	// Open the file
	file, err := os.Open(path)
	NoError(err)
	defer file.Close()

	values := make([]T, 0)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Parse to our requires ouput
		var val any
		if val, err = strconv.Atoi(line); err != nil {
			val = line
		}

		// Add the value
		values = append(values, val.(T))
	}
	NoError(scanner.Err())

	return values
}
