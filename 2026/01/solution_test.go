package day01

import "testing"

const example = "57 57 55 57 76 78 57 45 43 78 43 76 43 78 57 45 57 76 43 43 76"

func TestExample(t *testing.T) {
	tests := []struct {
		name string
		part func(string) (*int, error)
		want int
	}{
		{"part1", Part1, 186276},
		{"part2", Part2, 193050},
	}
	for _, tt := range tests {
		got, err := tt.part(example)
		if err != nil || *got != tt.want {
			t.Errorf("%s = %v, %v; want %d", tt.name, *got, err, tt.want)
		}
	}
}
