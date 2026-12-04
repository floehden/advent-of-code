// Package day04 solves Day 04: Perilous Pier.
//
// Part 1: for each barcode, the fewest printer instructions (shortest repeating
// pattern) that reproduce all readable colors; '?' may be any color.
// Part 2: the same for all lines joined into one long barcode.
package day04

import (
	"fmt"
	"strings"
)

func parse(input string) ([]string, error) {
	var barcodes []string
	for _, line := range strings.Split(input, "\n") {
		line = strings.ToLower(strings.TrimSpace(line))
		if line == "" {
			continue
		}
		if i := strings.IndexFunc(line, func(c rune) bool { return !strings.ContainsRune("roygbv?", c) }); i >= 0 {
			return nil, fmt.Errorf("unknown character in barcode: %q", line[i])
		}
		barcodes = append(barcodes, line)
	}
	return barcodes, nil
}

// fits reports whether repeating a pattern of length period can produce barcode.
// Position i is printed by instruction i % period, so all readable colors at
// positions with the same remainder must be equal (0 = not set yet).
func fits(barcode string, period int) bool {
	pattern := make([]byte, period)
	for i := range len(barcode) {
		color := barcode[i]
		if color == '?' {
			continue
		}
		slot := i % period
		if pattern[slot] == 0 {
			pattern[slot] = color
		} else if pattern[slot] != color {
			return false
		}
	}
	return true
}

func minInstructions(barcode string) int {
	for p := 1; p < len(barcode); p++ {
		if fits(barcode, p) {
			return p
		}
	}
	return len(barcode) // the full barcode always fits
}

func Part1(input string) (*int, error) {
	barcodes, err := parse(input)
	if err != nil {
		return nil, err
	}
	total := 0
	for _, barcode := range barcodes {
		total += minInstructions(barcode)
	}
	return &total, nil
}

func Part2(input string) (*int, error) {
	barcodes, err := parse(input)
	if err != nil {
		return nil, err
	}
	// The whole input is one barcode: join the lines and solve it like part 1.
	result := minInstructions(strings.Join(barcodes, ""))
	return &result, nil
}
