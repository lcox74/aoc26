package tools

import "slices"

// Number matches all built-in integer, floating-point, and complex types,
// as well as any custom types whose underlying type is one of them (~).
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~complex64 | ~complex128
}

// Map transforms a slice of type `a` into slice of type `b` using
// function `f`.
func Map[a any, b any](items []a, f func(a) b) []b {
	result := make([]b, len(items))

	for i, v := range items {
		result[i] = f(v)
	}

	return result
}

// Fold (FoldLeft) processes elements from left to right.
func Fold[a any, b any](items []a, initial b, fn func(acc b, item a) b) b {
	acc := initial

	for _, item := range items {
		acc = fn(acc, item)
	}

	return acc
}

// FoldR processes elements from right to left.
func FoldR[a any, b any](items []a, initial b, fn func(item a, acc b) b) b {
	acc := initial

	for _, item := range slices.Backward(items) {
		acc = fn(item, acc)
	}

	return acc
}

// Add is a simple function to use with folds to get the sum of the values
// together.
func Add[T Number](a, b T) T {
	return a + b
}

// Mul is a simple function to use with folds to get the product of the values
// together.
func Mul[T Number](a, b T) T {
	return a * b
}

// GetFreqs counts occurrences of any comparable item
func GetFreqs[T comparable](items []T) map[T]int {
	return Fold(items, make(map[T]int, len(items)), func(acc map[T]int, item T) map[T]int {
		acc[item]++
		return acc
	})
}

// Filter keeps the items that satisfy f.
func Filter[T any](items []T, f func(T) bool) []T {
	return Fold(items, []T{}, func(acc []T, item T) []T {
		if f(item) {
			acc = append(acc, item)
		}

		return acc
	})
}

// CountIf counts the items that satisfy f.
func CountIf[T any](items []T, f func(T) bool) int {
	return Fold(items, 0, func(acc int, item T) int {
		if f(item) {
			acc++
		}

		return acc
	})
}
