// Package day09 solves Day 09: Peaceful Parlor.
//
// Every non-obstruction tile is a trace with exactly two connections. Each
// side shared by two neighbouring traces is a connection that is unknown, yes
// or no (sides at the border or next to an obstruction are always no). Known
// traces fix their sides, and then these rules are applied until nothing
// changes:
//
//   - a trace with two "yes" sides has "no" on the other sides;
//   - a trace whose "yes" plus unknown sides are exactly two has "yes" on all of them;
//   - part 2 only: a side must not close a loop unless that loop holds every trace.
//
// Part 1 counts the tiles whose four sides end up known. Part 2 needs every
// side known, forming one closed loop.
package day09

import (
	"errors"
	"fmt"
	"strings"
)

// Directions: up, right, down, left.
var (
	dr = [4]int{-1, 0, 1, 0}
	dc = [4]int{0, 1, 0, -1}
)

type shape struct {
	tile     byte
	dirs     [2]int
	baseTime int
}

var shapes = []shape{
	{'|', [2]int{0, 2}, 2},
	{'-', [2]int{1, 3}, 3},
	{'F', [2]int{1, 2}, 5},
	{'7', [2]int{2, 3}, 7},
	{'L', [2]int{0, 1}, 11},
	{'J', [2]int{0, 3}, 13},
}

func shapeOf(tile byte) (shape, bool) {
	for _, s := range shapes {
		if s.tile == tile {
			return s, true
		}
	}
	return shape{}, false
}

// Side states.
const (
	unknown = iota
	yes
	no
)

// noSide marks a direction at the border or next to an obstruction.
const noSide = -1

func parse(input string) ([][]byte, error) {
	var grid [][]byte
	for _, line := range strings.Split(input, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			grid = append(grid, []byte(line))
		}
	}
	if len(grid) == 0 {
		return nil, errors.New("expected a non-empty rectangular grid")
	}
	for _, row := range grid {
		if len(row) != len(grid[0]) {
			return nil, errors.New("expected a non-empty rectangular grid")
		}
		for _, t := range row {
			if _, ok := shapeOf(t); !ok && t != '#' && t != '.' {
				return nil, fmt.Errorf("unknown tile: %c", t)
			}
		}
	}
	return grid, nil
}

// board holds the sides between neighbouring traces and the rules that decide them.
type board struct {
	grid       [][]byte
	w          int
	singleLoop bool
	// Tiles are numbered r*w + c. sides[i][d] is the side id of tile i in
	// direction d, or noSide.
	sides  [][4]int
	ends   [][2]int // side id -> its two tiles
	value  []int
	traces []int
	yes    []int
	unk    []int
	// Paths of "yes" sides: for a path end, the far end and the number of tiles.
	otherEnd []int
	length   []int
	closed   bool
	queue    []int
}

func newBoard(grid [][]byte, singleLoop bool) *board {
	h, w := len(grid), len(grid[0])
	b := &board{grid: grid, w: w, singleLoop: singleLoop, sides: make([][4]int, h*w)}
	for i := range b.sides {
		b.sides[i] = [4]int{noSide, noSide, noSide, noSide}
	}
	for r := range h {
		for c := range w {
			for _, d := range []int{1, 2} { // right and down, so each side is created once
				nr, nc := r+dr[d], c+dc[d]
				if nr < h && nc < w && grid[r][c] != '#' && grid[nr][nc] != '#' {
					a, n := r*w+c, nr*w+nc
					b.sides[a][d] = len(b.ends)
					b.sides[n][(d+2)%4] = len(b.ends)
					b.ends = append(b.ends, [2]int{a, n})
				}
			}
		}
	}
	b.value = make([]int, len(b.ends))
	b.yes = make([]int, h*w)
	b.unk = make([]int, h*w)
	b.otherEnd = make([]int, h*w)
	b.length = make([]int, h*w)
	for i := range h * w {
		if grid[i/w][i%w] != '#' {
			b.traces = append(b.traces, i)
		}
		for _, s := range b.sides[i] {
			if s != noSide {
				b.unk[i]++
			}
		}
		b.otherEnd[i] = i
		b.length[i] = 1
	}
	b.queue = append([]int(nil), b.traces...)
	return b
}

func (b *board) at(i int) string {
	return fmt.Sprintf("row %d, column %d", i/b.w+1, i%b.w+1)
}

func (b *board) setSide(s, value int) error {
	if b.value[s] != unknown {
		if b.value[s] != value {
			return fmt.Errorf("contradiction at %s", b.at(b.ends[s][0]))
		}
		return nil
	}
	a, n := b.ends[s][0], b.ends[s][1]
	b.value[s] = value
	b.unk[a]--
	b.unk[n]--
	b.queue = append(b.queue, a, n)
	if value == yes {
		b.yes[a]++
		b.yes[n]++
		if b.singleLoop {
			return b.join(a, n)
		}
	}
	return nil
}

// join tracks paths for part 2: a and n were just connected.
func (b *board) join(a, n int) error {
	ea, en := b.otherEnd[a], b.otherEnd[n]
	if ea == n { // a and n are the two ends of one path: it closes a loop
		if b.length[a] != len(b.traces) {
			return fmt.Errorf("loop without all traces closes at %s", b.at(a))
		}
		b.closed = true
		return nil
	}
	length := b.length[ea] + b.length[en]
	b.otherEnd[ea], b.otherEnd[en] = en, ea
	b.length[ea], b.length[en] = length, length
	if length < len(b.traces) {
		// The new path's two ends must not be joined directly. (For a path of
		// two tiles, the side between them is the one just set to yes.)
		for _, s := range b.sides[ea] {
			if s != noSide && b.value[s] == unknown && (b.ends[s][0] == en || b.ends[s][1] == en) {
				if err := b.setSide(s, no); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (b *board) propagate() error {
	for len(b.queue) > 0 {
		i := b.queue[len(b.queue)-1]
		b.queue = b.queue[:len(b.queue)-1]
		y, u := b.yes[i], b.unk[i]
		if y > 2 || y+u < 2 {
			return fmt.Errorf("no valid shape at %s", b.at(i))
		}
		if u > 0 && (y == 2 || y+u == 2) {
			value := yes
			if y == 2 {
				value = no
			}
			for _, s := range b.sides[i] {
				if s != noSide && b.value[s] == unknown {
					if err := b.setSide(s, value); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

// solve applies the known traces and the rules and returns the grid with deduced shapes.
func (b *board) solve() ([][]byte, error) {
	for _, i := range b.traces {
		sh, ok := shapeOf(b.grid[i/b.w][i%b.w])
		if !ok {
			continue
		}
		for d := range 4 {
			connects := d == sh.dirs[0] || d == sh.dirs[1]
			s := b.sides[i][d]
			switch {
			case s != noSide:
				value := no
				if connects {
					value = yes
				}
				if err := b.setSide(s, value); err != nil {
					return nil, err
				}
			case connects:
				return nil, fmt.Errorf("trace at %s connects to nothing", b.at(i))
			}
		}
	}
	if err := b.propagate(); err != nil {
		return nil, err
	}

	result := make([][]byte, len(b.grid))
	for r := range b.grid {
		result[r] = append([]byte(nil), b.grid[r]...)
	}
	for _, i := range b.traces {
		var values [4]int
		decided := true
		for d, s := range b.sides[i] {
			values[d] = no
			if s != noSide {
				values[d] = b.value[s]
			}
			decided = decided && values[d] != unknown
		}
		if !decided {
			continue
		}
		for _, sh := range shapes {
			if values[sh.dirs[0]] == yes && values[sh.dirs[1]] == yes {
				result[i/b.w][i%b.w] = sh.tile
			}
		}
	}
	return result, nil
}

func printTime(grid [][]byte) int {
	total := 0
	for r, row := range grid {
		for c, tile := range row {
			if s, ok := shapeOf(tile); ok {
				total += s.baseTime * (1 + r + 1000*c)
			}
		}
	}
	return total
}

func deduce(grid [][]byte) ([][]byte, error) {
	return newBoard(grid, false).solve()
}

func repair(grid [][]byte) ([][]byte, error) {
	b := newBoard(grid, true)
	result, err := b.solve()
	if err != nil {
		return nil, err
	}
	undecided := 0
	for _, v := range b.value {
		if v == unknown {
			undecided++
		}
	}
	if undecided > 0 || !b.closed {
		return nil, fmt.Errorf("the rules leave %d sides undecided; no single loop found", undecided)
	}
	return result, nil
}

func solveWith(input string, f func([][]byte) ([][]byte, error)) (*int, error) {
	grid, err := parse(input)
	if err != nil {
		return nil, err
	}
	result, err := f(grid)
	if err != nil {
		return nil, err
	}
	total := printTime(result)
	return &total, nil
}

func Part1(input string) (*int, error) { return solveWith(input, deduce) }

func Part2(input string) (*int, error) { return solveWith(input, repair) }
