package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	fn "github.com/lcox74/aoc26/tools"
)

// Instruction represents a single operation from the input as a sum to its
// position:
//
//	sum(locs[name] * name) = pos, done separately for x and y.
//
// It contains a mapping of is adjacent locations which is used to process and
// collapse the positions across the instructions.
type Instruction struct {
	locs map[string]float64
	pos  [2]float64
}

// Locations maps a location to the instruction that places it (with weight 1
// on that location). After all the elminations it should end up with a single
// Location with no additional locations in the instruction map, if it doesn't
// then the actual value is unknown and can't be collapsed.
type Locations map[string]*Instruction

func Parse(line string) *Instruction {
	parts := strings.Fields(line)

	// Vector Parser
	vec := func(s string) [2]float64 {
		x, y, _ := strings.Cut(s, ",")
		return [2]float64{
			float64(fn.Must(strconv.Atoi(x))),
			float64(fn.Must(strconv.Atoi(y))),
		}
	}

	switch parts[2] {
	case "at": // id = pos

		// (1 * id) = x,y
		// locs {A: 1}   pos {x, y}
		return &Instruction{
			map[string]float64{parts[0]: 1},
			vec(parts[3]),
		}

	case "between": // 2*id - a - b = 0
		inst := &Instruction{locs: map[string]float64{parts[0]: 2}}
		inst.locs[parts[3]]--
		inst.locs[parts[5]]--

		// (2 * id) + (-1 * a) + (-1 * b) = 0
		// locs {id: 2, a: -1, b: -1}   pos {0, 0}
		return inst
	}

	// (1*id) + (-1 * a) = diff
	// locs {id: 1, a: -1}   pos {dx, dy}
	inst := &Instruction{map[string]float64{parts[0]: 1}, vec(parts[2])}
	inst.locs[parts[4]]--

	return inst
}

// Apply substitutes the placed locations into inst, uses it to place one new
// location, then removes that location from the other instructions. This is
// an attempt at Gaussian elimination.
func (l Locations) Apply(inst *Instruction) Locations {
	sub := func(e *Instruction, c float64, o *Instruction) {
		for name, v := range o.locs {

			// Apply weight and and Eliminate
			e.locs[name] -= c * v
			if math.Abs(e.locs[name]) < 1e-9 {
				delete(e.locs, name)
			}
		}

		e.pos[0] -= c * o.pos[0]
		e.pos[1] -= c * o.pos[1]
	}

	// Removed placed locations from instruction
	for name, placed := range l {
		sub(inst, inst.locs[name], placed)
	}

	if len(inst.locs) == 0 {
		return l
	}

	// Rescale the instructions weight back to 1
	name := slices.Collect(maps.Keys(inst.locs))[0]
	sub(inst, 1-1/inst.locs[name], inst) // inst /= its weight

	// Removed this newly placed location from other instructions
	for _, other := range l {
		sub(other, other.locs[name], inst)
	}

	l[name] = inst
	return l
}

func main() {
	located := fn.Fold(
		fn.Map(fn.Input[string]("07/input.txt"), Parse),
		Locations{}, Locations.Apply,
	)

	part1 := fmt.Sprintf("%d,%d", int(located["SHOVEL"].pos[0]), int(located["SHOVEL"].pos[1]))
	part2 := fmt.Sprintf("%d,%d", int(located["X"].pos[0]), int(located["X"].pos[1]))

	fn.Output(part1, part2)
}
