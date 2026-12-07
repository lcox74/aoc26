package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	fn "github.com/lcox74/aoc26/tools"
)

type Adjacency map[string][]string

var adj Adjacency

func BFS(start string) map[string]int {
	dist, queue := map[string]int{start: 0}, []string{start}

	for len(queue) > 0 {
		for _, n := range adj[queue[0]] {
			if _, ok := dist[n]; !ok {
				dist[n] = dist[queue[0]] + 1
				queue = append(queue, n)
			}
		}

		queue = queue[1:]
	}

	return dist
}

func Precompute(n int) func(id string) fn.Vec {
	keys := slices.Collect(maps.Keys(adj))
	corners := fn.Filter(keys, func(id string) bool { return len(adj[id]) == 2 })

	dA := BFS(corners[0])
	dB := BFS(fn.Filter(corners, func(c string) bool { return dA[c] == n-1 })[0])

	return func(id string) fn.Vec {
		return fn.Vec{X: (dA[id] - dB[id] + n - 1) / 2, Y: (dA[id] + dB[id] - n + 1) / 2}
	}
}

func main() {
	input := fn.Input[string]("06/input.txt")

	// Parse and build Adjacency Map
	adj = make(map[string][]string)
	for _, line := range input {
		id, rest, _ := strings.Cut(line, "-")
		for n := range strings.SplitSeq(rest, ",") {
			adj[id] = append(adj[id], n)
			adj[n] = append(adj[n], id)
		}
	}

	// Precompute the BFS values of every light in respect to two corners of
	// the grid. We will need to figure out what the actual orientation is for
	// part 2.
	n := int(math.Sqrt(float64(len(adj))))
	getPos := Precompute(n)

	// Part 1: the middle is the middle in every orientation
	mid := fn.Vec{X: (n - 1) / 2, Y: (n - 1) / 2}
	part1 := fn.Filter(slices.Collect(maps.Keys(adj)), func(id string) bool {
		return getPos(id) == mid
	})[0]

	// Part 2: Rotate the from relative positions
	part2 := ""
	{
		t1, t2, t3 := fn.Vec{X: 47, Y: 30}, fn.Vec{X: 29, Y: 59}, fn.Vec{X: 56, Y: 35}

		p1 := getPos("1")
		target := getPos("2026").Sub(p1)

		// Our BFS Space Vector
		u, v := getPos("2").Sub(p1), getPos("3").Sub(p1)

		// Real Space Vector
		U, V := t2.Sub(t1), t3.Sub(t1)

		// Apply Transform
		d := u.Cross(v)
		a, b := target.Cross(v), u.Cross(target)
		realTarget := t1.Add(U.Scale(a).Add(V.Scale(b)).Div(d))

		part2 = fmt.Sprintf("%d,%d", realTarget.X, realTarget.Y)
	}

	fn.Output(part1, part2)
}
