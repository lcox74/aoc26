package tools

import (
	"fmt"
	"os"
)

// NoError is an assert on an error to ensure that it is `nil` if it isn't then
// it will panic and help you reconsider your life choices.
func NoError(err error) {
	if err != nil {
		fmt.Printf("error: the error value was not nil\n\t%v\n", err)
		os.Exit(1)
	}
}

func Must[T any](v T, err error) T {
	NoError(err)
	return v
}
