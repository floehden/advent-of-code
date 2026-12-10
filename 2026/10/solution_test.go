package day10

import "testing"

const example = `###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################

#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################

#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################
`

func TestExampleRegions(t *testing.T) {
	regions, err := parse(example)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{28, 36, 48}
	for i, grid := range regions {
		if got, err := minInstructions(grid); err != nil || got != want[i] {
			t.Errorf("region %d = %d, %v; want %d", i+1, got, err, want[i])
		}
	}
}

func TestExampleBroadcastRegions(t *testing.T) {
	regions, err := parse(example)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{21, 16, 34}
	for i, grid := range regions {
		if got, err := broadcastInstructions(grid); err != nil || got != want[i] {
			t.Errorf("region %d = %d, %v; want %d", i+1, got, err, want[i])
		}
	}
}

func TestExamplePart2(t *testing.T) {
	got, err := Part2(example)
	if err != nil || *got != 11424 {
		t.Errorf("Part2 = %v, %v; want 11424", got, err)
	}
}

func TestExamplePart1(t *testing.T) {
	got, err := Part1(example)
	if err != nil || *got != 48384 {
		t.Errorf("Part1 = %v, %v; want 48384", got, err)
	}
}
