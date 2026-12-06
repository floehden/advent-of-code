// Package day06 solves Day 06: Obscured Airfield.
//
// The lights form a square grid, described only by their wire connections.
// Part 1: the ID of the light in the middle of the grid.
// Part 2: rotate/flip the grid so lights 1, 2 and 3 land on given coordinates;
// where does light 2026 end up?
package day06

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// graph is undirected: light ID -> set of the lights it is wired to.
type graph map[int]map[int]bool

type point struct{ x, y int }

type anchor struct {
	light int
	at    point
}

// Part 2: where lights 1, 2 and 3 must go, and the light to find.
var anchors = []anchor{{1, point{47, 30}}, {2, point{29, 59}}, {3, point{56, 35}}}

const target = 2026

// symmetries are the 8 rotations and reflections of a square, as {a, b, c, d}
// for (x, y) -> (a*x + b*y, c*x + d*y).
var symmetries = [8][4]int{
	{1, 0, 0, 1}, {0, -1, 1, 0}, {-1, 0, 0, -1}, {0, 1, -1, 0}, // rotations
	{1, 0, 0, -1}, {-1, 0, 0, 1}, {0, 1, 1, 0}, {0, -1, -1, 0}, // reflections
}

func (g graph) add(light int) {
	if g[light] == nil {
		g[light] = map[int]bool{}
	}
}

func parse(input string) (graph, error) {
	g := graph{}
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		light, others, found := strings.Cut(line, "-")
		if !found {
			return nil, fmt.Errorf("missing '-' in line: %q", line)
		}
		a, err := strconv.Atoi(strings.TrimSpace(light))
		if err != nil {
			return nil, fmt.Errorf("not a light ID in line: %q", line)
		}
		g.add(a) // a light may have no connections listed on its own line
		for _, other := range strings.Split(others, ",") {
			if strings.TrimSpace(other) == "" {
				continue
			}
			b, err := strconv.Atoi(strings.TrimSpace(other))
			if err != nil {
				return nil, fmt.Errorf("not a light ID in line: %q", line)
			}
			g.add(b)
			g[a][b] = true
			g[b][a] = true
		}
	}
	if len(g) == 0 {
		return nil, errors.New("no lights found in input")
	}
	return g, nil
}

// distances is a breadth-first search: fewest wires from start to every light.
func distances(g graph, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	for len(queue) > 0 {
		light := queue[0]
		queue = queue[1:]
		for neighbor := range g[light] {
			if _, seen := dist[neighbor]; !seen {
				dist[neighbor] = dist[light] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	return dist
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// layout returns the grid side length and an (x, y) position for every light.
//
// Corner A goes at (0, 0) and a corner B on the same edge at (n-1, 0). In a
// grid, the wire distance is the x difference plus the y difference, so
// distA = x + y and distB = (n-1-x) + y, which gives x and y. The result is
// the real grid up to rotation and reflection.
func layout(g graph) (int, map[int]point, error) {
	side := int(math.Sqrt(float64(len(g))))
	if side*side != len(g) {
		return 0, nil, fmt.Errorf("%d lights don't form a square grid", len(g))
	}
	if side == 1 {
		for light := range g {
			return 1, map[int]point{light: {0, 0}}, nil
		}
	}

	var corners []int
	for light, wires := range g {
		if len(wires) == 2 {
			corners = append(corners, light)
		}
	}
	slices.Sort(corners)
	if len(corners) != 4 {
		return 0, nil, fmt.Errorf("expected 4 corner lights (2 wires each), found %d", len(corners))
	}
	fromA := distances(g, corners[0])
	// The corners on the same edge as A are n-1 away, the opposite one 2(n-1).
	i := slices.IndexFunc(corners, func(c int) bool {
		d, ok := fromA[c]
		return ok && d == side-1
	})
	if i < 0 {
		return 0, nil, errors.New("no corner on the same edge as the first corner")
	}
	fromB := distances(g, corners[i])

	positions := map[int]point{}
	seen := map[point]bool{}
	for light := range g {
		distA, ok := fromA[light]
		if !ok {
			return 0, nil, fmt.Errorf("light %d is not connected to the grid", light)
		}
		twiceX := distA - fromB[light] + side - 1
		p := point{twiceX / 2, distA - twiceX/2}
		if twiceX%2 != 0 || p.x < 0 || p.x >= side || p.y < 0 || p.y >= side {
			return 0, nil, fmt.Errorf("light %d doesn't fit in the grid", light)
		}
		// Check that it really is a grid: one light per position ...
		if seen[p] {
			return 0, nil, errors.New("two lights got the same grid position")
		}
		seen[p] = true
		positions[light] = p
	}
	// ... and wires only between neighbors.
	for light, wires := range g {
		for other := range wires {
			p, q := positions[light], positions[other]
			if abs(p.x-q.x)+abs(p.y-q.y) != 1 {
				return 0, nil, fmt.Errorf("wire %d-%d doesn't join neighboring lights", light, other)
			}
		}
	}
	return side, positions, nil
}

func middle(g graph) (int, error) {
	side, positions, err := layout(g)
	if err != nil {
		return 0, err
	}
	if side%2 == 0 {
		return 0, fmt.Errorf("a %dx%d grid has no single middle light", side, side)
	}
	center := point{(side - 1) / 2, (side - 1) / 2}
	for light, p := range positions {
		if p == center {
			return light, nil
		}
	}
	return 0, errors.New("no light in the middle") // unreachable for a valid layout
}

// place returns where light ends up once the grid is placed so anchors match.
//
// It tries every rotation/reflection M of the grid, moved so the first anchor
// lands on its coordinates: position = anchor1 + M * (gridLight - grid1).
// Connected lights stay 1 apart. The orientations that put all anchors in
// place must agree on where light goes.
func place(g graph, anchors []anchor, light int) (point, error) {
	_, grid, err := layout(g)
	if err != nil {
		return point{}, err
	}
	var missing []int
	for _, a := range append(slices.Clone(anchors), anchor{light: light}) {
		if _, ok := grid[a.light]; !ok {
			missing = append(missing, a.light)
		}
	}
	if len(missing) > 0 {
		return point{}, fmt.Errorf("lights not in the grid: %v", missing)
	}
	first, origin := anchors[0].at, grid[anchors[0].light]
	transform := func(m [4]int, lamp int) point {
		dx, dy := grid[lamp].x-origin.x, grid[lamp].y-origin.y
		return point{first.x + m[0]*dx + m[1]*dy, first.y + m[2]*dx + m[3]*dy}
	}

	results := map[point]bool{}
	for _, m := range symmetries {
		if !slices.ContainsFunc(anchors, func(a anchor) bool { return transform(m, a.light) != a.at }) {
			results[transform(m, light)] = true
		}
	}
	if len(results) != 1 {
		return point{}, fmt.Errorf("expected one placement of light %d, found %d", light, len(results))
	}
	for p := range results {
		return p, nil
	}
	panic("unreachable")
}

func Part1(input string) (*int, error) {
	g, err := parse(input)
	if err != nil {
		return nil, err
	}
	result, err := middle(g)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func Part2(input string) (*string, error) {
	g, err := parse(input)
	if err != nil {
		return nil, err
	}
	p, err := place(g, anchors, target)
	if err != nil {
		return nil, err
	}
	result := fmt.Sprintf("%d,%d", p.x, p.y)
	return &result, nil
}
