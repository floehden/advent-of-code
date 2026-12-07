// Package day07 solves Day 07: Lava Flows.
//
// Part 1: resolve the location instructions and return the SHOVEL's coordinates.
//
// Instructions come in three forms:
//
//	X is at 123,456
//	Y is -2,+8 from X
//	Z is between X and Y
//
// Many instructions are unrelated: some refer to locations that are never
// defined, and some names are defined more than once (only one of those
// definitions can actually be resolved). So instead of recursing from SHOVEL,
// every instruction whose inputs are known is applied until nothing changes.
//
// Part 2: return the coordinates of the location named X. X cannot be reached
// by applying instructions one at a time, because it depends on locations that
// are only fixed by several instructions together. So all instructions are
// treated as one system of linear equations and solved exactly (math/big.Rat).
package day07

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

type point struct{ x, y int }

type kind int

const (
	at kind = iota
	from
	between
)

type rule struct {
	kind   kind
	name   string
	offset point  // at: the position; from: the offset
	a, b   string // from: base in a; between: a and b
}

func parsePoint(text string) (point, error) {
	xs, ys, ok := strings.Cut(text, ",")
	if !ok {
		return point{}, fmt.Errorf("invalid coordinates %q", text)
	}
	x, errX := strconv.Atoi(xs)
	y, errY := strconv.Atoi(ys)
	if errX != nil || errY != nil {
		return point{}, fmt.Errorf("invalid coordinates %q", text)
	}
	return point{x, y}, nil
}

func parseLine(line string) (rule, error) {
	name, rest, ok := strings.Cut(line, " is ")
	if !ok {
		return rule{}, fmt.Errorf("unknown instruction: %q", line)
	}
	if p, found := strings.CutPrefix(rest, "at "); found {
		pt, err := parsePoint(p)
		return rule{kind: at, name: name, offset: pt}, err
	}
	if pair, found := strings.CutPrefix(rest, "between "); found {
		a, b, ok := strings.Cut(pair, " and ")
		if !ok {
			return rule{}, fmt.Errorf("unknown instruction: %q", line)
		}
		return rule{kind: between, name: name, a: a, b: b}, nil
	}
	offset, base, ok := strings.Cut(rest, " from ")
	if !ok {
		return rule{}, fmt.Errorf("unknown instruction: %q", line)
	}
	pt, err := parsePoint(offset) // Atoi accepts a leading '+'
	return rule{kind: from, name: name, offset: pt, a: base}, err
}

func parse(input string) ([]rule, error) {
	var rules []rule
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		r, err := parseLine(line)
		if err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}
	return rules, nil
}

func midpoint(a, b point) (point, error) {
	sx, sy := a.x+b.x, a.y+b.y
	if sx%2 != 0 || sy%2 != 0 {
		return point{}, fmt.Errorf("midpoint of %v and %v is not on whole coordinates", a, b)
	}
	return point{sx / 2, sy / 2}, nil
}

// apply returns the position this rule gives; ok is false if its inputs are
// not known yet.
func apply(r rule, known map[string]point) (p point, ok bool, err error) {
	switch r.kind {
	case at:
		return r.offset, true, nil
	case from:
		base, found := known[r.a]
		return point{base.x + r.offset.x, base.y + r.offset.y}, found, nil
	default:
		pa, foundA := known[r.a]
		pb, foundB := known[r.b]
		if !foundA || !foundB {
			return point{}, false, nil
		}
		p, err := midpoint(pa, pb)
		return p, true, err
	}
}

// resolve applies every resolvable rule until nothing changes (a fixed point).
func resolve(rules []rule) (map[string]point, error) {
	known := map[string]point{}
	pending := rules
	for {
		var stillPending []rule
		for _, r := range pending {
			p, ok, err := apply(r, known)
			if err != nil {
				return nil, err
			}
			if !ok {
				stillPending = append(stillPending, r)
				continue
			}
			if existing, found := known[r.name]; found && existing != p {
				return nil, fmt.Errorf("conflicting positions for %s: %v and %v", r.name, existing, p)
			}
			known[r.name] = p
		}
		if len(stillPending) == len(pending) {
			return known, nil
		}
		pending = stillPending
	}
}

func Part1(input string) (*string, error) {
	rules, err := parse(input)
	if err != nil {
		return nil, err
	}
	known, err := resolve(rules)
	if err != nil {
		return nil, err
	}
	shovel, ok := known["SHOVEL"]
	if !ok {
		return nil, fmt.Errorf("the SHOVEL's location cannot be determined")
	}
	result := fmt.Sprintf("%d,%d", shovel.x, shovel.y)
	return &result, nil
}

// row is a sparse linear row: variable -> coefficient.
type row map[string]*big.Rat

type equation struct {
	coeffs   row
	constant *big.Rat
}

// equations builds one linear equation per rule, for one coordinate
// (axis 0 = x, 1 = y):
//
//	N is at c            ->  N = c
//	N is d from B        ->  N - B = d
//	N is between A and B ->  2N - A - B = 0
func equations(rules []rule, axis int) []equation {
	pick := func(p point) int64 {
		if axis == 0 {
			return int64(p.x)
		}
		return int64(p.y)
	}
	var eqs []equation
	for _, r := range rules {
		coeffs := row{}
		add := func(name string, c int64) {
			if coeffs[name] == nil {
				coeffs[name] = new(big.Rat)
			}
			coeffs[name].Add(coeffs[name], big.NewRat(c, 1))
			if coeffs[name].Sign() == 0 {
				delete(coeffs, name)
			}
		}
		var constant int64
		switch r.kind {
		case at:
			add(r.name, 1)
			constant = pick(r.offset)
		case from:
			add(r.name, 1)
			add(r.a, -1)
			constant = pick(r.offset)
		default:
			add(r.name, 2)
			add(r.a, -1)
			add(r.b, -1)
		}
		eqs = append(eqs, equation{coeffs, big.NewRat(constant, 1)})
	}
	return eqs
}

// subtractScaled does target -= factor * source, dropping zero entries.
func subtractScaled(target row, factor *big.Rat, source row) {
	for k, v := range source {
		if target[k] == nil {
			target[k] = new(big.Rat)
		}
		target[k].Sub(target[k], new(big.Rat).Mul(factor, v))
		if target[k].Sign() == 0 {
			delete(target, k)
		}
	}
}

// solveLinear runs Gauss-Jordan elimination on sparse rows and returns all
// determined variables. pivots maps a variable to its row in reduced form: the
// pivot has coefficient 1 and the row contains no other pivot variable. A
// variable is determined if its row contains nothing else.
func solveLinear(eqs []equation) (map[string]*big.Rat, error) {
	pivots := map[string]*equation{}
	for _, eq := range eqs {
		r, constant := eq.coeffs, eq.constant
		// Eliminate all known pivots. Pivot rows only contain their own pivot
		// plus free variables, so one pass is enough.
		var known []string
		for v := range r {
			if pivots[v] != nil {
				known = append(known, v)
			}
		}
		for _, v := range known {
			factor := new(big.Rat).Set(r[v])
			subtractScaled(r, factor, pivots[v].coeffs)
			constant.Sub(constant, new(big.Rat).Mul(factor, pivots[v].constant))
		}
		if len(r) == 0 {
			if constant.Sign() != 0 {
				return nil, errors.New("the instructions contradict each other")
			}
			continue // redundant equation
		}
		pivot := ""
		for v := range r {
			if pivot == "" || v < pivot { // deterministic choice
				pivot = v
			}
		}
		factor := new(big.Rat).Set(r[pivot])
		for _, c := range r {
			c.Quo(c, factor)
		}
		constant.Quo(constant, factor)
		// Remove the new pivot from all existing pivot rows (keeps them reduced).
		for _, other := range pivots {
			if g := other.coeffs[pivot]; g != nil {
				g = new(big.Rat).Set(g)
				subtractScaled(other.coeffs, g, r)
				other.constant.Sub(other.constant, new(big.Rat).Mul(g, constant))
			}
		}
		pivots[pivot] = &equation{r, constant}
	}
	determined := map[string]*big.Rat{}
	for v, eq := range pivots {
		if len(eq.coeffs) == 1 {
			determined[v] = eq.constant
		}
	}
	return determined, nil
}

func locate(rules []rule, name string) (point, error) {
	var coords [2]int
	for axis := range 2 {
		solved, err := solveLinear(equations(rules, axis))
		if err != nil {
			return point{}, err
		}
		value, ok := solved[name]
		if !ok {
			return point{}, fmt.Errorf("the location of %s cannot be determined", name)
		}
		if !value.IsInt() {
			return point{}, fmt.Errorf("%s is not on whole coordinates: %s", name, value)
		}
		coords[axis] = int(value.Num().Int64())
	}
	return point{coords[0], coords[1]}, nil
}

func Part2(input string) (*string, error) {
	rules, err := parse(input)
	if err != nil {
		return nil, err
	}
	x, err := locate(rules, "X")
	if err != nil {
		return nil, err
	}
	result := fmt.Sprintf("%d,%d", x.x, x.y)
	return &result, nil
}
