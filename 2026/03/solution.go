// Package day03 solves Day 03: Foggy Forest.
//
// Part 1: count the grid-aligned squares that have a tree (#) on all four corners.
// Part 2: count such squares at any rotation.
package day03

import (
	"fmt"
	"strings"
)

func parse(input string) ([]string, error) {
	var rows []string
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if i := strings.IndexFunc(line, func(c rune) bool { return c != '#' && c != '.' }); i >= 0 {
			return nil, fmt.Errorf("unknown character in map: %q", line[i])
		}
		rows = append(rows, line)
	}
	return rows, nil
}

func isTree(rows []string, row, col int) bool {
	return row < len(rows) && col < len(rows[row]) && rows[row][col] == '#'
}

func Part1(input string) (*int, error) {
	rows, err := parse(input)
	if err != nil {
		return nil, err
	}
	count := 0
	for r, line := range rows {
		var trees []int
		for c := range len(line) {
			if line[c] == '#' {
				trees = append(trees, c)
			}
		}
		// Every pair of trees in a row is the top edge of at most one square:
		// the one whose side equals their distance, extending downwards.
		for i, left := range trees {
			for _, right := range trees[i+1:] {
				side := right - left
				if isTree(rows, r+side, left) && isTree(rows, r+side, right) {
					count++
				}
			}
		}
	}
	return &count, nil
}

type point struct{ r, c int }

func Part2(input string) (*int, error) {
	rows, err := parse(input)
	if err != nil {
		return nil, err
	}
	var trees []point
	for r, line := range rows {
		for c := range len(line) {
			if line[c] == '#' {
				trees = append(trees, point{r, c})
			}
		}
	}
	at := func(r, c int) bool { return r >= 0 && c >= 0 && isTree(rows, r, c) }

	count := 0
	for _, a := range trees {
		for _, b := range trees {
			dr, dc := b.r-a.r, b.c-a.c
			// Walking around a square, its four edges are one vector rotated by
			// 90° each time. Exactly one of them points right and not up
			// (dc > 0, dr >= 0), so only that edge is used: every square once.
			if dc <= 0 || dr < 0 {
				continue
			}
			// Rotate (dr, dc) by 90°: (dc, -dr). The other two corners are
			// b and a moved by that rotated vector.
			if at(b.r+dc, b.c-dr) && at(a.r+dc, a.c-dr) {
				count++
			}
		}
	}
	return &count, nil
}
