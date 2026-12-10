// Package day10 solves Day 10: Icy Expanse.
//
// Robots are interchangeable, so a region's answer is the cheapest assignment
// of robots to distinct shelters, where the cost of a pair is the BFS distance
// in the maze. Blocking never costs extra: when a robot's path is blocked by
// another robot, the two can swap destinations, which keeps the total the same.
//
// The assignment is a DP over subsets of shelters: robot i (in a fixed order)
// picks a shelter not yet in the subset.
//
// Part 2 (broadcast): every robot lives in its own walled compartment, so
// robots never meet; each one is a small automaton (tile = state, move =
// input) and we need the shortest move sequence that leaves all of them in a
// shelter. That's an A* search over the joint positions. Its heuristic is the
// exact answer for the hardest pair of robots, precomputed by a backward BFS
// for every pair.
package day10

import (
	"container/heap"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"strings"
)

const inf = math.MaxInt

type point struct{ r, c int }

func parse(input string) ([][]string, error) {
	text := strings.ReplaceAll(input, "\r", "")
	var regions [][]string
	for _, block := range strings.Split(strings.TrimSpace(text), "\n\n") {
		var grid []string
		for _, line := range strings.Split(block, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				if i := strings.IndexFunc(line, func(r rune) bool { return !strings.ContainsRune("#.@S", r) }); i >= 0 {
					return nil, fmt.Errorf("unknown tile: %c", line[i])
				}
				grid = append(grid, line)
			}
		}
		regions = append(regions, grid)
	}
	return regions, nil
}

// distances returns BFS distances from start to every tile (inf if unreachable).
func distances(grid []string, start point) [][]int {
	dist := make([][]int, len(grid))
	for r := range grid {
		dist[r] = make([]int, len(grid[r]))
		for c := range dist[r] {
			dist[r][c] = inf
		}
	}
	dist[start.r][start.c] = 0
	queue := []point{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, n := range []point{{p.r - 1, p.c}, {p.r + 1, p.c}, {p.r, p.c - 1}, {p.r, p.c + 1}} {
			if n.r >= 0 && n.r < len(grid) && n.c >= 0 && n.c < len(grid[n.r]) &&
				grid[n.r][n.c] != '#' && dist[n.r][n.c] == inf {
				dist[n.r][n.c] = dist[p.r][p.c] + 1
				queue = append(queue, n)
			}
		}
	}
	return dist
}

func minInstructions(grid []string) (int, error) {
	var robots, shelters []point
	for r, row := range grid {
		for c := range len(row) {
			switch row[c] {
			case '@':
				robots = append(robots, point{r, c})
			case 'S':
				shelters = append(shelters, point{r, c})
			}
		}
	}
	if len(robots) > len(shelters) {
		return 0, fmt.Errorf("%d robots but only %d shelters", len(robots), len(shelters))
	}

	// cost[i][j]: instructions for robot i to reach shelter j
	cost := make([][]int, len(robots))
	for i := range cost {
		cost[i] = make([]int, len(shelters))
	}
	for j, s := range shelters {
		dist := distances(grid, s)
		for i, robot := range robots {
			cost[i][j] = dist[robot.r][robot.c]
		}
	}

	// best[mask]: cheapest way to place the first popcount(mask) robots on the shelters in mask
	n := len(shelters)
	best := make([]int, 1<<n)
	for m := range best {
		best[m] = inf
	}
	best[0] = 0
	result := inf
	for mask := range 1 << n {
		i := bits.OnesCount(uint(mask))
		if best[mask] == inf {
			continue
		}
		if i == len(robots) {
			result = min(result, best[mask])
			continue
		}
		for j := range n {
			if mask>>j&1 == 0 && cost[i][j] != inf {
				next := mask | 1<<j
				best[next] = min(best[next], best[mask]+cost[i][j])
			}
		}
	}
	if result == inf {
		return 0, errors.New("not every robot can reach its own shelter")
	}
	return result, nil
}

func Part1(input string) (*int, error) {
	regions, err := parse(input)
	if err != nil {
		return nil, err
	}
	product := 1
	for _, grid := range regions {
		cost, err := minInstructions(grid)
		if err != nil {
			return nil, err
		}
		product *= cost
	}
	return &product, nil
}

// ---------------------------------------------------------------- part 2

// moves: up, down, left, right.
var moves = [4]point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// robot is one robot's compartment as a small automaton: tiles are states,
// moves are inputs.
type robot struct {
	tiles   []point
	start   int
	step    [][4]int // step[x][d]: tile after broadcasting move d (a blocked robot stays put)
	shelter []bool
	back    [4][][]int // back[d][x]: tiles that move d takes to x
}

func newRobot(grid []string, start point) *robot {
	dist := distances(grid, start)
	rb := &robot{}
	index := map[point]int{}
	for r, row := range dist {
		for c, d := range row {
			if d != inf {
				index[point{r, c}] = len(rb.tiles)
				rb.tiles = append(rb.tiles, point{r, c})
			}
		}
	}
	rb.start = index[start]
	rb.step = make([][4]int, len(rb.tiles))
	for d := range 4 {
		rb.back[d] = make([][]int, len(rb.tiles))
	}
	for x, p := range rb.tiles {
		rb.shelter = append(rb.shelter, grid[p.r][p.c] == 'S')
		for d, m := range moves {
			y, ok := index[point{p.r + m.r, p.c + m.c}]
			if !ok {
				y = x
			}
			rb.step[x][d] = y
			rb.back[d][y] = append(rb.back[d][y], x)
		}
	}
	return rb
}

// pairDistances returns dist[x*len(b.tiles)+y]: the fewest broadcasts to put
// both robots in shelters, from a on tile x and b on tile y (-1 if impossible).
// Backward BFS from all goal pairs.
func pairDistances(a, b *robot) []int {
	m := len(b.tiles)
	dist := make([]int, len(a.tiles)*m)
	var queue [][2]int
	for x := range a.tiles {
		for y := range m {
			dist[x*m+y] = -1
			if a.shelter[x] && b.shelter[y] {
				dist[x*m+y] = 0
				queue = append(queue, [2]int{x, y})
			}
		}
	}
	for head := 0; head < len(queue); head++ {
		x, y := queue[head][0], queue[head][1]
		for d := range 4 {
			for _, px := range a.back[d][x] {
				for _, py := range b.back[d][y] {
					if dist[px*m+py] < 0 {
						dist[px*m+py] = dist[x*m+y] + 1
						queue = append(queue, [2]int{px, py})
					}
				}
			}
		}
	}
	return dist
}

type pairTable struct {
	i, j, m int
	dist    []int
}

// node is an A* heap entry.
type node struct {
	f, g  int
	state []int
}

type nodeHeap []node

func (h nodeHeap) Len() int { return len(h) }
func (h nodeHeap) Less(a, b int) bool {
	if h[a].f != h[b].f {
		return h[a].f < h[b].f
	}
	return h[a].g > h[b].g // ties go to the deeper state
}
func (h nodeHeap) Swap(a, b int) { h[a], h[b] = h[b], h[a] }
func (h *nodeHeap) Push(x any)   { *h = append(*h, x.(node)) }
func (h *nodeHeap) Pop() any {
	old := *h
	n := old[len(old)-1]
	*h = old[:len(old)-1]
	return n
}

func key(state []int) string {
	return fmt.Sprint(state)
}

func broadcastInstructions(grid []string) (int, error) {
	var robots []*robot
	for r, row := range grid {
		for c := range len(row) {
			if row[c] == '@' {
				robots = append(robots, newRobot(grid, point{r, c}))
			}
		}
	}
	for _, rb := range robots {
		count := 0
		for _, p := range rb.tiles {
			if grid[p.r][p.c] == '@' {
				count++
			}
		}
		if count > 1 {
			return 0, errors.New("robots sharing a compartment are not supported")
		}
	}

	// Heuristic: the hardest pair of robots alone already needs this many broadcasts.
	var pairs []pairTable
	for i := range robots {
		for j := i + 1; j < len(robots); j++ {
			pairs = append(pairs, pairTable{i, j, len(robots[j].tiles), pairDistances(robots[i], robots[j])})
		}
	}
	estimate := func(state []int) int {
		best := 0
		for _, p := range pairs {
			d := p.dist[state[p.i]*p.m+state[p.j]]
			if d < 0 {
				return -1 // this pair can never finish together
			}
			best = max(best, d)
		}
		return best
	}

	impossible := errors.New("the robots can never all be in shelters at once")
	start := make([]int, len(robots))
	for i, rb := range robots {
		start[i] = rb.start
	}
	h := estimate(start)
	if h < 0 {
		return 0, impossible
	}
	// A*: the heuristic is consistent, so the first goal popped is optimal.
	bestG := map[string]int{key(start): 0}
	open := &nodeHeap{{h, 0, start}}
	for open.Len() > 0 {
		cur := heap.Pop(open).(node)
		if bestG[key(cur.state)] < cur.g {
			continue
		}
		done := true
		for i, rb := range robots {
			done = done && rb.shelter[cur.state[i]]
		}
		if done {
			return cur.g, nil
		}
		for d := range 4 {
			next := make([]int, len(robots))
			for i, rb := range robots {
				next[i] = rb.step[cur.state[i]][d]
			}
			k := key(next)
			if old, seen := bestG[k]; seen && old <= cur.g+1 {
				continue
			}
			if h := estimate(next); h >= 0 {
				bestG[k] = cur.g + 1
				heap.Push(open, node{cur.g + 1 + h, cur.g + 1, next})
			}
		}
	}
	return 0, impossible
}

func Part2(input string) (*int, error) {
	regions, err := parse(input)
	if err != nil {
		return nil, err
	}
	product := 1
	for _, grid := range regions {
		cost, err := broadcastInstructions(grid)
		if err != nil {
			return nil, err
		}
		product *= cost
	}
	return &product, nil
}
