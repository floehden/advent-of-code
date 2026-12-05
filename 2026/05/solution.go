// Package day05 solves Day 05: Rhythmic Factory.
//
// Part 1: the sum of every distinct number a fancy microwave can display after
// at most three button presses, starting from 0.
// Part 2: the same for any number of presses, with a four-digit screen: a
// button that would go above 9999 does nothing.
package day05

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type kind int

const (
	appendDigits kind = iota
	multiply
	divide
	replace
	octal
	backspace
)

// button is one microwave button. digits/old/new hold the digit strings for
// append and replace; n holds the factor or divisor for multiply and divide.
type button struct {
	kind     kind
	digits   string
	n        int
	old, new string
}

var (
	buttonRe   = regexp.MustCompile(`\[([^\]]*)\]`)
	appendRe   = regexp.MustCompile(`^\d+$`)
	multiplyRe = regexp.MustCompile(`^\*(\d+)$`)
	divideRe   = regexp.MustCompile(`^/(\d+)$`)
	replaceRe  = regexp.MustCompile(`^(\d+)->(\d+)$`)
)

func parseNumber(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("number too large: %s", s)
	}
	return n, nil
}

func parseButton(label string) (button, error) {
	label = strings.TrimSpace(label)
	switch {
	case appendRe.MatchString(label):
		return button{kind: appendDigits, digits: label}, nil
	case multiplyRe.MatchString(label):
		n, err := parseNumber(multiplyRe.FindStringSubmatch(label)[1])
		return button{kind: multiply, n: n}, err
	case divideRe.MatchString(label):
		n, err := parseNumber(divideRe.FindStringSubmatch(label)[1])
		if err == nil && n == 0 {
			err = errors.New("button [/0] divides by zero")
		}
		return button{kind: divide, n: n}, err
	case replaceRe.MatchString(label):
		m := replaceRe.FindStringSubmatch(label)
		return button{kind: replace, old: m[1], new: m[2]}, nil
	case label == "oct":
		return button{kind: octal}, nil
	case label == "bksp":
		return button{kind: backspace}, nil
	}
	return button{}, fmt.Errorf("unknown button: [%s]", label)
}

func parse(input string) ([]button, error) {
	var buttons []button
	for _, m := range buttonRe.FindAllStringSubmatch(input, -1) {
		b, err := parseButton(m[1])
		if err != nil {
			return nil, err
		}
		buttons = append(buttons, b)
	}
	if len(buttons) == 0 {
		return nil, errors.New("no buttons found in input")
	}
	return buttons, nil
}

// press returns the displayed value after pressing b while value is shown.
// ok is false if the result does not fit in an int.
func press(value int, b button) (result int, ok bool) {
	switch b.kind {
	case appendDigits:
		if value == 0 {
			return toInt(b.digits)
		}
		return toInt(strconv.Itoa(value) + b.digits)
	case multiply:
		if b.n != 0 && value > math.MaxInt/b.n {
			return 0, false
		}
		return value * b.n, true
	case divide:
		return value / b.n, true
	case replace:
		return toInt(strings.ReplaceAll(strconv.Itoa(value), b.old, b.new))
	case octal:
		return toInt(strconv.FormatInt(int64(value), 8))
	case backspace:
		return value / 10, true
	}
	panic(fmt.Sprintf("unknown button kind %d", b.kind))
}

// toInt parses a digit string; ok is false if it does not fit in an int.
func toInt(digits string) (int, bool) {
	n, err := strconv.Atoi(digits)
	return n, err == nil
}

// noLimit turns off the press limit or the value limit in reachable.
const noLimit = -1

// screenMax is the largest value a four-digit screen can show (part 2).
const screenMax = 9999

// reachable returns every value reachable from 0.
//
// presses: at most this many button presses (noLimit = any number).
// limit: the largest value the screen can show; a button that would go above
// it does nothing (noLimit = no limit, and an int overflow is an error).
//
// Breadth-first: each round presses every button on the values that were new
// in the previous round, until the press limit or until nothing new appears.
// A value seen earlier was reached with fewer presses, so its successors are
// already covered.
func reachable(buttons []button, presses, limit int) (map[int]bool, error) {
	seen := map[int]bool{0: true}
	frontier := []int{0}
	for round := 0; len(frontier) > 0 && (presses == noLimit || round < presses); round++ {
		var next []int
		for _, value := range frontier {
			for _, b := range buttons {
				shown, ok := press(value, b)
				switch {
				case !ok && limit == noLimit:
					return nil, errors.New("displayed value got too large for int")
				case !ok || (limit != noLimit && shown > limit):
					continue // the button does nothing
				}
				if !seen[shown] {
					seen[shown] = true
					next = append(next, shown)
				}
			}
		}
		frontier = next
	}
	return seen, nil
}

func sum(seen map[int]bool) *int {
	total := 0
	for value := range seen {
		total += value
	}
	return &total
}

func Part1(input string) (*int, error) {
	buttons, err := parse(input)
	if err != nil {
		return nil, err
	}
	seen, err := reachable(buttons, 3, noLimit)
	if err != nil {
		return nil, err
	}
	return sum(seen), nil
}

func Part2(input string) (*int, error) {
	buttons, err := parse(input)
	if err != nil {
		return nil, err
	}
	seen, err := reachable(buttons, noLimit, screenMax)
	if err != nil {
		return nil, err
	}
	return sum(seen), nil
}
