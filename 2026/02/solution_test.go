package day02

import "testing"

func TestExamples(t *testing.T) {
	tests := []struct {
		part    string
		fn      func(string) (*int, error)
		program string
		want    int
	}{
		{"part1", Part1, "obbvb", 16},
		{"part1", Part1, "roygbv", 11},
		{"part1", Part1, "vbgyor", 30},
		{"part1", Part1, "vvvvvv", 35},
		{"part2", Part2, "rybryb", 32},
		{"part2", Part2, "vrvbvg", 33},
		{"part2", Part2, "groovyyoyo", 55},
		{"part2", Part2, "roygbvroygbvroygbv", 103},
	}
	for _, tt := range tests {
		got, err := tt.fn(tt.program)
		if err != nil {
			t.Errorf("%s(%q) error: %v", tt.part, tt.program, err)
		} else if *got != tt.want {
			t.Errorf("%s(%q) = %d; want %d", tt.part, tt.program, *got, tt.want)
		}
	}
}
