package day05

import (
	"maps"
	"slices"
	"testing"
)

const example = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func TestButtonExamples(t *testing.T) {
	cases := []struct {
		start  int
		labels []string
		want   int
	}{
		{0, []string{"3"}, 3},
		{0, []string{"3", "3"}, 33},
		{0, []string{"*11"}, 0},
		{123, []string{"*11"}, 1353},
		{118, []string{"/7"}, 16},
		{118, []string{"/7", "/7"}, 2},
		{101, []string{"1->8"}, 808},
		{0, []string{"0->8"}, 8},
		{123, []string{"oct"}, 173},
		{123, []string{"oct", "oct"}, 255},
		{26, []string{"bksp"}, 2},
		{26, []string{"bksp", "bksp", "bksp"}, 0},
	}
	for _, c := range cases {
		value := c.start
		for _, label := range c.labels {
			b, err := parseButton(label)
			if err != nil {
				t.Fatal(err)
			}
			var ok bool
			if value, ok = press(value, b); !ok {
				t.Fatalf("%s overflowed", label)
			}
		}
		if value != c.want {
			t.Errorf("%d %v = %d; want %d", c.start, c.labels, value, c.want)
		}
	}
}

func TestExampleReachable(t *testing.T) {
	buttons, err := parse(example)
	if err != nil {
		t.Fatal(err)
	}
	seen, err := reachable(buttons, 3, noLimit)
	if err != nil {
		t.Fatal(err)
	}
	var got []int
	for value := range seen {
		got = append(got, value)
	}
	slices.Sort(got)
	want := []int{0, 1, 2, 4, 5, 8, 9, 11, 13, 36, 40, 49, 81, 89, 99, 119, 121, 143, 729, 819, 891, 999}
	if !slices.Equal(got, want) {
		t.Errorf("reachable = %v; want %v", got, want)
	}
}

func TestExamplePart1(t *testing.T) {
	got, err := Part1(example)
	if err != nil || *got != 4268 {
		t.Errorf("Part1 = %v, %v; want 4268", got, err)
	}
}

func TestScreenLimit(t *testing.T) {
	// From the task: [*2] on 4096 gives 8192, on 8192 it does nothing.
	buttons, err := parse("[4096] [*2]")
	if err != nil {
		t.Fatal(err)
	}
	seen, err := reachable(buttons, noLimit, screenMax)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]bool{0: true, 4096: true, 8192: true}
	if !maps.Equal(seen, want) {
		t.Errorf("reachable = %v; want %v", seen, want)
	}
}

func TestExamplePart2(t *testing.T) {
	got, err := Part2(example)
	if err != nil || *got != 35332647 {
		t.Errorf("Part2 = %v, %v; want 35332647", got, err)
	}
}
