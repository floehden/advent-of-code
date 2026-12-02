// Package day01 solves Day 01: Dusty Shed.
//
// Part 1: multiply together the three IDs that appear most often.
// Part 2: multiply together the three IDs that appear least often.
package day01

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func parse(input string) ([]int, error) {
	fields := strings.Fields(input)
	ids := make([]int, 0, len(fields))
	for _, field := range fields {
		id, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("not a number: %q", field)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

type idCount struct{ id, count int }

// productOfExtremes multiplies the n most (or least) frequent IDs.
//
// It errors if the selection is ambiguous, i.e. the n-th and (n+1)-th IDs
// in the frequency ranking appear equally often.
func productOfExtremes(input string, mostCommon bool, n int) (int, error) {
	ids, err := parse(input)
	if err != nil {
		return 0, err
	}
	counts := map[int]int{}
	for _, id := range ids {
		counts[id]++
	}
	ranking := make([]idCount, 0, len(counts))
	for id, count := range counts {
		ranking = append(ranking, idCount{id, count})
	}
	sort.Slice(ranking, func(i, j int) bool {
		if mostCommon {
			return ranking[i].count > ranking[j].count
		}
		return ranking[i].count < ranking[j].count
	})

	if len(ranking) < n {
		return 0, fmt.Errorf("input contains fewer than %d distinct IDs", n)
	}
	if len(ranking) > n && ranking[n-1].count == ranking[n].count {
		return 0, fmt.Errorf("ambiguous: IDs %d and %d tie at position %d (%d occurrences)",
			ranking[n-1].id, ranking[n].id, n, ranking[n-1].count)
	}
	product := 1
	for _, entry := range ranking[:n] {
		product *= entry.id
	}
	return product, nil
}

func Part1(input string) (*int, error) {
	result, err := productOfExtremes(input, true, 3)
	return &result, err
}

func Part2(input string) (*int, error) {
	result, err := productOfExtremes(input, false, 3)
	return &result, err
}
