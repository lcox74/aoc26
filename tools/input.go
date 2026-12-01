package tools

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func GetInput[T int | string](path string) []T {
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
