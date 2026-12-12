// Advent of Code 2026 runner (Go).
//
// Each day lives in its own folder (01, 02, ...) containing a solution.go
// (package dayNN) with Part1(input string) and Part2(input string).
// Register new days in the solvers map below.
//
// Usage (from the 2026 folder):
//
//	go run . 1
//	go run . 1 -i 01/input.txt -o results/day01.txt -p 1
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	day01 "aoc2026/01"
	day02 "aoc2026/02"
	day03 "aoc2026/03"
	day04 "aoc2026/04"
	day05 "aoc2026/05"
	day06 "aoc2026/06"
	day07 "aoc2026/07"
	day08 "aoc2026/08"
	day09 "aoc2026/09"
	day10 "aoc2026/10"
	day11 "aoc2026/11"
	day12 "aoc2026/12"
)

// Solver takes the raw input and returns the answer (nil = not solved yet).
type Solver func(input string) (any, error)

// wrap turns a day's typed Part function into a Solver.
func wrap[T any](f func(string) (*T, error)) Solver {
	return func(input string) (any, error) {
		answer, err := f(input)
		if err != nil || answer == nil {
			return nil, err
		}
		return *answer, nil
	}
}

var solvers = map[int][2]Solver{
	1:  {wrap(day01.Part1), wrap(day01.Part2)},
	2:  {wrap(day02.Part1), wrap(day02.Part2)},
	3:  {wrap(day03.Part1), wrap(day03.Part2)},
	4:  {wrap(day04.Part1), wrap(day04.Part2)},
	5:  {wrap(day05.Part1), wrap(day05.Part2)},
	6:  {wrap(day06.Part1), wrap(day06.Part2)},
	7:  {wrap(day07.Part1), wrap(day07.Part2)},
	8:  {wrap(day08.Part1), wrap(day08.Part2)},
	9:  {wrap(day09.Part1), wrap(day09.Part2)},
	10: {wrap(day10.Part1), wrap(day10.Part2)},
	11: {wrap(day11.Part1), wrap(day11.Part2)},
	12: {wrap(day12.Part1), wrap(day12.Part2)},
}

type options struct {
	day    int
	input  string
	output string
	part   int
}

// parseArgs allows flags before and after the positional day number,
// matching the Python and Rust runners.
func parseArgs(args []string) (options, error) {
	var opts options
	fs := flag.NewFlagSet("aoc", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: go run . <day> [-i INPUT] [-o OUTPUT] [-p {1,2}]")
		fs.PrintDefaults()
	}
	for _, name := range []string{"i", "input"} {
		fs.StringVar(&opts.input, name, "", "path to the puzzle input (default: <day>/input.txt)")
	}
	for _, name := range []string{"o", "output"} {
		fs.StringVar(&opts.output, name, "", "file to write the results to (default: print only)")
	}
	for _, name := range []string{"p", "part"} {
		fs.IntVar(&opts.part, name, 0, "run only this part, 1 or 2 (default: both)")
	}

	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return opts, err
		}
		if fs.NArg() == 0 {
			break
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}

	if len(positional) != 1 {
		fs.Usage()
		return opts, errors.New("expected exactly one day number")
	}
	day, err := strconv.Atoi(positional[0])
	if err != nil {
		return opts, fmt.Errorf("invalid day %q", positional[0])
	}
	if opts.part != 0 && opts.part != 1 && opts.part != 2 {
		return opts, fmt.Errorf("invalid part %d (choose 1 or 2)", opts.part)
	}
	opts.day = day
	return opts, nil
}

// sourceDir returns the folder this file was compiled from (the 2026 folder),
// so the default input is found from any working directory, like Rust's
// CARGO_MANIFEST_DIR. Falls back to the current directory if the path is not
// known (e.g. a binary built with -trimpath).
func sourceDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(file) {
		return "."
	}
	return filepath.Dir(file)
}

func run() error {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		return err
	}
	parts, ok := solvers[opts.day]
	if !ok {
		return fmt.Errorf("no solution found for day %d", opts.day)
	}

	inputPath := opts.input
	if inputPath == "" {
		inputPath = filepath.Join(sourceDir(), fmt.Sprintf("%02d", opts.day), "input.txt")
	}
	raw, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("input file not found: %w", err)
	}
	text := strings.TrimPrefix(string(raw), "\xef\xbb\xbf") // UTF-8 BOM

	selected := []int{1, 2}
	if opts.part != 0 {
		selected = []int{opts.part}
	}
	lines := []string{fmt.Sprintf("Day %02d", opts.day)}
	for _, part := range selected {
		start := time.Now()
		answer, err := parts[part-1](text)
		if err != nil {
			return err
		}
		elapsed := float64(time.Since(start).Microseconds()) / 1000
		if answer == nil {
			answer = "not solved"
		}
		lines = append(lines, fmt.Sprintf("Part %d: %v  (%.2f ms)", part, answer, elapsed))
	}

	output := strings.Join(lines, "\n")
	fmt.Println(output)
	if opts.output != "" {
		if err := os.MkdirAll(filepath.Dir(opts.output), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(opts.output, []byte(output+"\n"), 0o644); err != nil {
			return err
		}
		abs, _ := filepath.Abs(opts.output)
		fmt.Println("Results written to", abs)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
