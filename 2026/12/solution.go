// Package day12 solves Day 12: Unfathomable Workshop.
//
// Each room type has a template (a square grid of room names) and a maze (walls
// and floor, with one door in the middle of each side). The workshop is room T's
// template, expanded 8 times (every name replaced by that room's template), then
// every name replaced by its maze.
// Part 1: the fewest steps from any open cell in the leftmost column to any open
// cell in the rightmost column.
//
// The map is far too large to build (19^10 cells per side). Instead, every block
// (a room type expanded k times) is summed up by the distances between the four
// doors in the middle of its sides. That is exact here because the doors away
// from the middle of a block's side never lead to another door on its edge; the
// code checks this at every level.
// Part 2: there is no puzzle; the last star comes free with the other 23.
package day12

import (
	"container/heap"
	"errors"
	"fmt"
	"math"
	"strings"
)

const (
	top        = 'T'
	expansions = 8
	inf        = math.MaxInt
)

// Doors, in the order N, E, S, W.
const (
	north = iota
	east
	south
	west
)

// step: leaving through door p, move (di, dj) into the neighbor and arrive at
// its door.
var step = [4]struct{ di, dj, door int }{{-1, 0, south}, {0, 1, west}, {1, 0, north}, {0, -1, east}}

// distances[p][q] is the number of steps between doors p and q (inf if not
// connected).
type distances [4][4]int

// node is a door of a sub-block in a block's template.
type node struct{ i, j, door int }

type room struct {
	template []string
	maze     []string
}

func parse(input string) (int, map[byte]room, error) {
	rooms := map[byte]room{}
	chunks := strings.Split(input, `Room "`)
	for _, chunk := range chunks[1:] {
		name, body, found := strings.Cut(chunk, `":`)
		if !found || len(name) != 1 {
			return 0, nil, fmt.Errorf("expected 'Room \"X\":', got %q", name)
		}
		lines := strings.Fields(body)
		size := 0
		if len(lines) > 0 {
			size = len(lines[0])
		}
		if len(lines) != 2*size {
			return 0, nil, fmt.Errorf("room %q: expected a %dx%d template and maze", name, size, size)
		}
		for _, l := range lines {
			if len(l) != size {
				return 0, nil, fmt.Errorf("room %q: expected a %dx%d template and maze", name, size, size)
			}
		}
		rooms[name[0]] = room{lines[:size], lines[size:]}
	}
	t, ok := rooms[top]
	if !ok {
		return 0, nil, fmt.Errorf("no room %q in input", string(rune(top)))
	}
	n := len(t.template)
	for name, r := range rooms {
		if len(r.template) != n || n%2 == 0 {
			return 0, nil, fmt.Errorf("room %q: all rooms must be the same odd size", name)
		}
		for _, line := range r.template {
			for k := range len(line) {
				if _, ok := rooms[line[k]]; !ok {
					return 0, nil, fmt.Errorf("room %q uses unknown room %q", name, line[k])
				}
			}
		}
		doors := map[[2]int]bool{}
		for _, c := range doorCells(n) {
			doors[c] = true
		}
		for row, line := range r.maze {
			for col := range len(line) {
				if line[col] != '#' && line[col] != '.' {
					return 0, nil, fmt.Errorf("room %q: maze may only contain '#' and '.'", name)
				}
				onEdge := row == 0 || row == n-1 || col == 0 || col == n-1
				if onEdge && (line[col] == '.') != doors[[2]int{row, col}] {
					return 0, nil, fmt.Errorf("room %q: the edge must be wall except one door per side", name)
				}
			}
		}
	}
	return n, rooms, nil
}

func doorCells(n int) [4][2]int {
	m := n / 2
	return [4][2]int{{0, m}, {m, n - 1}, {n - 1, m}, {m, 0}}
}

// roomDistances returns the steps between the room's four doors inside its
// maze (BFS).
func roomDistances(maze []string) distances {
	n := len(maze)
	cells := doorCells(n)
	var result distances
	for p, start := range cells {
		dist := map[[2]int]int{start: 0}
		queue := [][2]int{start}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, s := range step {
				a, b := cur[0]+s.di, cur[1]+s.dj
				next := [2]int{a, b}
				if _, seen := dist[next]; !seen && a >= 0 && a < n && b >= 0 && b < n && maze[a][b] == '.' {
					dist[next] = dist[cur] + 1
					queue = append(queue, next)
				}
			}
		}
		for q, cell := range cells {
			if d, ok := dist[cell]; ok {
				result[p][q] = d
			} else {
				result[p][q] = inf
			}
		}
	}
	return result
}

type item struct {
	d int
	node
}
type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(a, b int) bool { return q[a].d < q[b].d }
func (q queue) Swap(a, b int)      { q[a], q[b] = q[b], q[a] }
func (q *queue) Push(x any)        { *q = append(*q, x.(item)) }
func (q *queue) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}

// shortest is Dijkstra over a block's door graph from several start doors.
// It returns the distance to every door (inf = unreachable).
func shortest(template []string, dist map[byte]distances, sources []node) [][][4]int {
	n := len(template)
	best := make([][][4]int, n)
	for i := range best {
		best[i] = make([][4]int, n)
		for j := range best[i] {
			best[i][j] = [4]int{inf, inf, inf, inf}
		}
	}
	q := &queue{}
	for _, s := range sources {
		heap.Push(q, item{0, s})
	}
	for q.Len() > 0 {
		cur := heap.Pop(q).(item)
		i, j, p := cur.i, cur.j, cur.door
		if best[i][j][p] != inf {
			continue
		}
		best[i][j][p] = cur.d
		inside := dist[template[i][j]]
		for door := range 4 {
			if door != p && inside[p][door] != inf && best[i][j][door] == inf {
				heap.Push(q, item{cur.d + inside[p][door], node{i, j, door}})
			}
		}
		s := step[p]
		a, b := i+s.di, j+s.dj
		if a >= 0 && a < n && b >= 0 && b < n && best[a][b][s.door] == inf {
			heap.Push(q, item{cur.d + 1, node{a, b, s.door}})
		}
	}
	return best
}

// middle returns the sub-block door in the middle of the block's side door.
func middle(n, door int) node {
	m := n / 2
	return [4]node{{0, m, north}, {m, n - 1, east}, {n - 1, m, south}, {m, 0, west}}[door]
}

// edgeDoors returns every sub-block door on the outside of the block.
func edgeDoors(n int) []node {
	var result []node
	for k := range n {
		result = append(result, node{0, k, north}, node{k, n - 1, east}, node{n - 1, k, south}, node{k, 0, west})
	}
	return result
}

// checkMiddleDoors fails unless only the middle doors of the block's sides are
// useful. A door on the block's edge is useful if it connects, inside the
// block, to another door on the edge. If at every level only middle doors are
// useful, paths only ever cross between blocks at middle doors, and the
// middle-door distances are exact.
func checkMiddleDoors(template []string, dist map[byte]distances, name byte, level int) error {
	n := len(template)
	edge := edgeDoors(n)
	for _, door := range edge {
		if door == middle(n, door.door) {
			continue
		}
		reach := shortest(template, dist, []node{door})
		for _, other := range edge {
			if other != door && reach[other.i][other.j][other.door] != inf {
				return fmt.Errorf("room %q at level %d: door %v away from the middle connects "+
					"to another edge door; the middle-door shortcut isn't exact", name, level, door)
			}
		}
	}
	return nil
}

func fewestSteps(n int, rooms map[byte]room, expansions int) (int, error) {
	// Level 0: every room is one maze.
	dist := map[byte]distances{}
	for name, r := range rooms {
		dist[name] = roomDistances(r.maze)
	}
	// Level k: a block is its template filled with level k-1 blocks.
	for level := 1; level <= expansions; level++ {
		next := map[byte]distances{}
		for name, r := range rooms {
			if err := checkMiddleDoors(r.template, dist, name, level); err != nil {
				return 0, err
			}
			var d distances
			for p := range 4 {
				best := shortest(r.template, dist, []node{middle(n, p)})
				for q := range 4 {
					m := middle(n, q)
					d[p][q] = best[m.i][m.j][m.door]
				}
			}
			next[name] = d
		}
		dist = next
	}
	// The workshop: the top template filled with fully expanded blocks. Start at
	// the left door of any left-column block, end at any right-column block.
	var starts []node
	for i := range n {
		starts = append(starts, node{i, 0, west})
	}
	best := shortest(rooms[top].template, dist, starts)
	steps := inf
	for i := range n {
		steps = min(steps, best[i][n-1][east])
	}
	if steps == inf {
		return 0, errors.New("no path from the leftmost to the rightmost column")
	}
	return steps, nil
}

func Part1(input string) (*int, error) {
	n, rooms, err := parse(input)
	if err != nil {
		return nil, err
	}
	result, err := fewestSteps(n, rooms, expansions)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func Part2(input string) (*string, error) {
	note := "no puzzle: the last star is free"
	return &note, nil
}
