// Package day11 solves Day 11: Sprawling Warehouse.
//
// A program for a one-register machine: each line is `acc = acc + X` or
// `acc = X - acc`, optionally followed by `if acc < Y` / `if acc > Y`.
// Part 1: run it top to bottom with the accumulator starting at item 2026.
// Part 2: the program really maps locations to items; count every integer
// starting value that ends at 2026.
package day11

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const item = 2026

var lineRe = regexp.MustCompile(`^acc = (?:acc \+ (-?\d+)|(-?\d+) - acc)(?: if acc ([<>]) (-?\d+))?$`)

// instruction is `acc = acc + x` (subFrom false) or `acc = x - acc`
// (subFrom true), run only if `acc cond y` holds; cond 0 means always.
type instruction struct {
	subFrom bool
	x       int64
	cond    byte
	y       int64
}

func parse(input string) ([]instruction, error) {
	var program []instruction
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		m := lineRe.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("unknown instruction: %q", line)
		}
		var ins instruction
		var err error
		if m[1] != "" {
			ins.x, err = strconv.ParseInt(m[1], 10, 64)
		} else {
			ins.subFrom = true
			ins.x, err = strconv.ParseInt(m[2], 10, 64)
		}
		if err == nil && m[3] != "" {
			ins.cond = m[3][0]
			ins.y, err = strconv.ParseInt(m[4], 10, 64)
		}
		if err != nil {
			return nil, fmt.Errorf("number too large in: %q", line)
		}
		program = append(program, ins)
	}
	if len(program) == 0 {
		return nil, errors.New("no instructions found in input")
	}
	return program, nil
}

// run returns the accumulator after running every instruction once, top to
// bottom. Results outside int64 are an error.
func run(program []instruction, acc int64) (int64, error) {
	for _, ins := range program {
		if ins.cond == '<' && !(acc < ins.y) || ins.cond == '>' && !(acc > ins.y) {
			continue
		}
		a, x := acc, ins.x
		if ins.subFrom {
			if a == math.MinInt64 {
				return 0, errors.New("accumulator overflowed int64")
			}
			a = -a // x - acc = x + (-acc)
		}
		if (x > 0 && a > math.MaxInt64-x) || (x < 0 && a < math.MinInt64-x) {
			return 0, errors.New("accumulator overflowed int64")
		}
		acc = a + x
	}
	return acc, nil
}

// Part 2 counts over all integers. "Infinity" is 2^62; limit keeps every real
// breakpoint far away from it (each instruction moves the infinite ends by at
// most |X|).
const (
	inf   = int64(1) << 62
	limit = int64(1) << 60
)

// piece is one piece of a step function over the integers: every value from
// lo to hi (inclusive) has count. Values not in any piece have count 0.
type piece struct {
	lo, hi int64
	count  uint64
}

// addPieces sums overlapping pieces into sorted, disjoint pieces.
func addPieces(pieces []piece) ([]piece, error) {
	var bounds []int64
	for _, p := range pieces {
		bounds = append(bounds, p.lo, p.hi+1)
	}
	slices.Sort(bounds)
	bounds = slices.Compact(bounds)
	var result []piece
	for i := 0; i+1 < len(bounds); i++ {
		start, end := bounds[i], bounds[i+1]-1
		var count uint64
		for _, p := range pieces {
			if p.lo <= start && end <= p.hi {
				if count+p.count < count {
					return nil, errors.New("count overflowed uint64")
				}
				count += p.count
			}
		}
		if count == 0 {
			continue
		}
		if n := len(result); n > 0 && result[n-1].hi == start-1 && result[n-1].count == count {
			result[n-1].hi = end // merge with an equal neighbor
		} else {
			result = append(result, piece{start, end, count})
		}
	}
	return result, nil
}

// step returns the counts after one instruction, from the counts before it.
// Values where the condition fails keep their count. Values where it holds
// move: `acc + x` shifts a piece, `x - acc` mirrors it. Moved and kept pieces
// can overlap; their counts add up.
func step(pieces []piece, ins instruction) ([]piece, error) {
	var result []piece
	for _, p := range pieces {
		applyLo, applyHi := p.lo, p.hi
		keepLo, keepHi := int64(1), int64(0) // empty
		switch ins.cond {
		case '<': // applies to lo..y-1, keeps y..hi
			applyHi = min(p.hi, ins.y-1)
			keepLo, keepHi = max(p.lo, ins.y), p.hi
		case '>': // applies to y+1..hi, keeps lo..y
			applyLo = max(p.lo, ins.y+1)
			keepLo, keepHi = p.lo, min(p.hi, ins.y)
		}
		if keepLo <= keepHi {
			result = append(result, piece{keepLo, keepHi, p.count})
		}
		if applyLo <= applyHi {
			if ins.subFrom {
				result = append(result, piece{ins.x - applyHi, ins.x - applyLo, p.count})
			} else {
				result = append(result, piece{applyLo + ins.x, applyHi + ins.x, p.count})
			}
		}
	}
	return addPieces(result)
}

func abs64(n int64) uint64 {
	if n < 0 {
		return uint64(-n)
	}
	return uint64(n)
}

// countInputs returns how many starting values (any integer) make the program
// return output.
func countInputs(program []instruction, output int64) (uint64, error) {
	var size uint64
	for _, ins := range program {
		size += abs64(ins.x) + abs64(ins.y)
		if size > uint64(limit) {
			return 0, errors.New("numbers in the program are too large for part 2")
		}
	}
	pieces := []piece{{-inf, inf, 1}} // before the first instruction: every value once
	for _, ins := range program {
		var err error
		if pieces, err = step(pieces, ins); err != nil {
			return 0, err
		}
	}
	for _, p := range pieces {
		if p.lo <= output && output <= p.hi {
			return p.count, nil
		}
	}
	return 0, nil
}

func Part1(input string) (*int64, error) {
	program, err := parse(input)
	if err != nil {
		return nil, err
	}
	result, err := run(program, item)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func Part2(input string) (*uint64, error) {
	program, err := parse(input)
	if err != nil {
		return nil, err
	}
	// The program really maps location IDs to item numbers: count the
	// locations that give item 2026.
	result, err := countInputs(program, item)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
