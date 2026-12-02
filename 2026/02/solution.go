// Package day02 solves Day 02: Fulminating Farmland.
//
// Part 1: total distance a robot travels along the repeating waypoint
// pattern "roygbv", always moving to the next waypoint of the given color.
// Part 2: rearrange the program greedily so every move is as long as possible.
package day02

import (
	"fmt"
	"strings"
)

const colors = "roygbv"
const n = len(colors)

// parse converts the program into color indices (r=0, o=1, ..., v=5).
func parse(input string) ([]int, error) {
	program := strings.ToLower(strings.Join(strings.Fields(input), ""))
	indices := make([]int, 0, len(program))
	for _, c := range program {
		index := strings.IndexRune(colors, c)
		if index < 0 {
			return nil, fmt.Errorf("unknown color in program: %q", c)
		}
		indices = append(indices, index)
	}
	return indices, nil
}

// step is the distance from color index position to the next waypoint of
// color target. Always between 1 and 6: the current waypoint itself does not
// count, so going to the same color travels a full cycle of 6.
func step(position, target int) int {
	return (target-position-1+n)%n + 1
}

func Part1(input string) (*int, error) {
	program, err := parse(input)
	if err != nil {
		return nil, err
	}
	position, total := 0, 0 // starts on red
	for _, color := range program {
		total += step(position, color)
		position = color
	}
	return &total, nil
}

func Part2(input string) (*int, error) {
	program, err := parse(input)
	if err != nil {
		return nil, err
	}
	var remaining [n]int
	for _, color := range program {
		remaining[color]++
	}

	position, total := 0, 0 // starts on red
	for range program {
		// back = 0 -> distance 6, back = 1 -> distance 5, ...
		color := -1
		for back := range n {
			if candidate := (position - back + n) % n; remaining[candidate] > 0 {
				color = candidate
				break
			}
		}
		remaining[color]--
		total += step(position, color)
		position = color
	}
	return &total, nil
}
