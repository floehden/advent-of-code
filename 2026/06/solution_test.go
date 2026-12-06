package day06

import (
	"maps"
	"testing"
)

const example = "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3"

func TestExamplePart1(t *testing.T) {
	got, err := Part1(example)
	if err != nil || *got != 6 {
		t.Errorf("Part1 = %v, %v; want 6", got, err)
	}
}

func TestExampleCornerDistances(t *testing.T) {
	// 4--9--2
	// |  |  |
	// 1--6--5
	// |  |  |
	// 3--8--7
	g, err := parse(example)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]int{4: 0, 9: 1, 1: 1, 2: 2, 6: 2, 3: 2, 5: 3, 8: 3, 7: 4}
	if got := distances(g, 4); !maps.Equal(got, want) {
		t.Errorf("distances from 4 = %v; want %v", got, want)
	}
}

func TestEvenGridHasNoMiddle(t *testing.T) {
	if _, err := Part1("1-2,3\n4-2,3"); err == nil {
		t.Error("Part1 on a 2x2 grid: want an error")
	}
}

func TestExampleLayoutIsAGrid(t *testing.T) {
	g, err := parse(example)
	if err != nil {
		t.Fatal(err)
	}
	side, positions, err := layout(g)
	if err != nil {
		t.Fatal(err)
	}
	// Corner 2 is the smallest corner ID, so it goes at (0, 0).
	if side != 3 || positions[2] != (point{0, 0}) || positions[6] != (point{1, 1}) {
		t.Errorf("layout = %d, %v; want side 3, 2 at (0,0), 6 at (1,1)", side, positions)
	}
}

func TestExamplePart2(t *testing.T) {
	g, err := parse(example)
	if err != nil {
		t.Fatal(err)
	}
	exampleAnchors := []anchor{{1, point{11, 20}}, {2, point{10, 22}}, {3, point{12, 20}}}
	got, err := place(g, exampleAnchors, 7)
	if err != nil || got != (point{12, 22}) {
		t.Errorf("place = %v, %v; want {12 22}", got, err)
	}
}
