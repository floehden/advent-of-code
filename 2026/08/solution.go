// Package day08 solves Day 08: Word Pass.
//
// Step N appends the N letters starting at the N-th letter, reversed. Instead
// of building the string, every password letter is traced back to the letter
// it was copied from until it lands in the seed, which also works for part 2's
// start of about 10^14.
package day08

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const part2Offset = 100_000_000_000_000

// parse returns the seed, the 1-based password start and the password length.
func parse(input string) (seed string, start, length int, err error) {
	found := 0
	for _, line := range strings.Split(input, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "Seed":
			seed = value
			found++
		case "Password start":
			if start, err = strconv.Atoi(value); err != nil {
				return
			}
			found++
		case "Password length":
			if length, err = strconv.Atoi(value); err != nil {
				return
			}
			found++
		}
	}
	if found != 3 {
		err = errors.New("expected 'Seed:', 'Password start:' and 'Password length:' lines")
	}
	return
}

// extend runs the extension steps literally (used in tests to cross-check letterAt).
func extend(seed string, minLength int) ([]byte, error) {
	letters := []byte(seed)
	for step := 1; len(letters) < minLength; step++ {
		if 2*step-1 > len(letters) {
			return nil, fmt.Errorf("seed too short: step %d needs %d letters", step, 2*step-1)
		}
		for i := 2*step - 2; i >= step-1; i-- {
			letters = append(letters, letters[i])
		}
	}
	return letters, nil
}

// isqrt returns floor(sqrt(n)).
func isqrt(n int) int {
	r := int(math.Sqrt(float64(n)))
	for r*r > n {
		r--
	}
	for (r+1)*(r+1) <= n {
		r++
	}
	return r
}

// stepOf returns, for a 0-based position past the seed, the step that wrote it
// and the offset within that step. Before step N the string has
// seedLen + (N-1)N/2 letters.
func stepOf(seedLen, pos int) (step, offset int) {
	x := pos - seedLen
	m := (isqrt(8*x+1) - 1) / 2 // largest m with m(m+1)/2 <= x
	return m + 1, x - m*(m+1)/2
}

// checkSeed makes sure every step up to the one writing lastPos finds enough
// letters. Step s needs 2s-1 letters and has seedLen + s(s-1)/2; the margin
// grows from step 3 on, so checking steps 1..3 is enough.
func checkSeed(seedLen, lastPos int) error {
	if lastPos < seedLen {
		return nil
	}
	lastStep, _ := stepOf(seedLen, lastPos)
	for s := 1; s <= min(lastStep, 3); s++ {
		if 2*s-1 > seedLen+s*(s-1)/2 {
			return fmt.Errorf("seed too short: step %d needs %d letters", s, 2*s-1)
		}
	}
	return nil
}

// letterAt returns the letter at 0-based pos of the (conceptually) extended string.
func letterAt(seed string, pos int) byte {
	for pos >= len(seed) {
		step, k := stepOf(len(seed), pos)
		pos = 2*step - 2 - k // step copies indices step-1 .. 2*step-2 reversed
	}
	return seed[pos]
}

func password(seed string, start, length int) (string, error) {
	if start < 1 || length < 1 {
		return "", errors.New("password start and length must be at least 1")
	}
	if err := checkSeed(len(seed), start+length-2); err != nil {
		return "", err
	}
	letters := make([]byte, length)
	for i := range letters {
		letters[i] = letterAt(seed, start-1+i)
	}
	return string(letters), nil
}

func solve(input string, offset int) (*string, error) {
	seed, start, length, err := parse(input)
	if err != nil {
		return nil, err
	}
	result, err := password(seed, start+offset, length)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func Part1(input string) (*string, error) { return solve(input, 0) }

func Part2(input string) (*string, error) { return solve(input, part2Offset) }
