package day03

import (
	"strings"
	"testing"
)

func TestExamplesPart1(t *testing.T) {
	tests := []struct {
		grid string
		want int
	}{
		{"#...#\n.....\n.....\n.....\n#...#", 1},
		{"#..#\n.##.\n.##.\n#..#", 2},
		{"#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#", 2},
		{"#.#.#\n.....\n#.#.#\n.....\n#.#.#", 5},
		{"#####\n#####\n#####\n#####\n#####", 30},
	}
	for _, tt := range tests {
		got, err := Part1(tt.grid)
		if err != nil {
			t.Errorf("Part1 error: %v\n%s", err, tt.grid)
		} else if *got != tt.want {
			t.Errorf("Part1 = %d; want %d\n%s", *got, tt.want, tt.grid)
		}
	}
}

func TestExamplesPart2(t *testing.T) {
	tests := []struct {
		grid string
		want int
	}{
		{"#...#\n.....\n.....\n.....\n#...#", 1},
		{".#...\n....#\n.....\n#....\n...#.", 1},
		{"#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#", 6},
		{"#.###\n.##.#\n##.##\n.#.#.\n.##.#", 5},
		{strings.Repeat("#######\n", 7), 196},
	}
	for _, tt := range tests {
		got, err := Part2(tt.grid)
		if err != nil {
			t.Errorf("Part2 error: %v\n%s", err, tt.grid)
		} else if *got != tt.want {
			t.Errorf("Part2 = %d; want %d\n%s", *got, tt.want, tt.grid)
		}
	}
}
