package main

import (
	"fmt"
	"maps"
	"math"
	"os"
	"strconv"
	"strings"

	fn "github.com/lcox74/aoc26/tools"
)

const (
	ABS int = iota
	PNT
	BTW
)

type Node struct {
	nodetype int

	pos fn.Vec

	diff  fn.Vec
	point string

	a string
	b string
}

func Parse(input []string) map[string]Node {
	nodes := make(map[string]Node)

	// Lazy Ascii to Int
	atoi := func(s string) int { return fn.Must(strconv.Atoi(s)) }

	for _, line := range input {
		parts := strings.Fields(line)

		id := parts[0]

		switch parts[2] {
		case "at":
			x, y, _ := strings.Cut(parts[3], ",")
			nodes[id] = Node{
				nodetype: ABS,
				pos:      fn.Vec{X: atoi(x), Y: atoi(y)},
			}
			continue

		case "between":
			nodes[id] = Node{
				nodetype: BTW,
				a:        parts[3],
				b:        parts[5],
			}
			continue
		}

		x, y, _ := strings.Cut(parts[2], ",")
		nodes[id] = Node{
			nodetype: PNT,
			diff:     fn.Vec{X: atoi(x), Y: atoi(y)},
			point:    parts[4],
		}
	}

	return nodes
}

func plotSVG(nodes map[string]Node, path string) {
	minX, minY := math.MaxInt, math.MaxInt
	maxX, maxY := math.MinInt, math.MinInt

	for _, n := range nodes {
		minX, maxX = min(minX, n.pos.X), max(maxX, n.pos.X)
		minY, maxY = min(minY, n.pos.Y), max(maxY, n.pos.Y)
	}

	f := fn.Must(os.Create(path))
	defer f.Close()

	fmt.Fprintf(f, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%d %d %d %d" style="background:white">`,
		minX-50, minY-50, maxX-minX+100, maxY-minY+100)

	for id, n := range nodes {
		fmt.Fprintf(f, `<circle cx="%d" cy="%d" r="15"><title>%s %d,%d</title></circle>`,
			n.pos.X, n.pos.Y, id, n.pos.X, n.pos.Y)
	}

	fmt.Fprint(f, `</svg>`)
}

func main() {
	input := fn.Input[string]("07/input.txt")

	//input := []string{
	//	"A is at 10606,13707",
	//	"B is +17,-161 from A",
	//	"C is -91,+60 from D",
	//	"E is at 10379,13888",
	//	"G is +0,-0 from H",
	//	"SHOVEL is between F and C",
	//	"F is at 9960,13817",
	//	"D is between E and B",
	//}

	nodes := Parse(input)

	keys := maps.Clone(nodes)
	for len(keys) > 0 {
		for key := range keys {
			switch nodes[key].nodetype {
			case ABS:
				delete(keys, key)
			case PNT:
				if nodes[nodes[key].point].nodetype == ABS {
					nodes[key] = Node{
						nodetype: ABS,
						pos:      nodes[nodes[key].point].pos.Add(nodes[key].diff),
					}
					delete(keys, key)
				}
			case BTW:
				if nodes[nodes[key].a].nodetype == ABS && nodes[nodes[key].b].nodetype == ABS {
					nodes[key] = Node{
						nodetype: ABS,
						pos:      nodes[nodes[key].a].pos.Lerp(nodes[nodes[key].b].pos, 0.5),
					}
					delete(keys, key)
				}
			}
		}
	}
	plotSVG(nodes, "07/plot.svg")

	part1 := fmt.Sprintf("%d,%d", nodes["SHOVEL"].pos.X, nodes["SHOVEL"].pos.Y)
	part2 := 0
	fn.Output(part1, part2)
}
