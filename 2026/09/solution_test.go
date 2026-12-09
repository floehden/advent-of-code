package day09

import (
	"strings"
	"testing"
)

const (
	example1 = "...#..\n......\nF...F.\nL..7..\n......\n...#..\n"
	example2 = "F-7\n|#|\nL-J\n"
	example3 = "..........\n.|.F..|...\n..|....-..\n...L.F-..J\nL...#...-.\n" +
		".....-...|\n..7#L..|..\n|.........\n..||..-.-.\n..........\n"
)

func show(t *testing.T, input string, f func([][]byte) ([][]byte, error)) string {
	t.Helper()
	grid, err := parse(input)
	if err != nil {
		t.Fatal(err)
	}
	result, err := f(grid)
	if err != nil {
		t.Fatal(err)
	}
	rows := make([]string, len(result))
	for i, row := range result {
		rows[i] = string(row)
	}
	return strings.Join(rows, "\n")
}

func check(t *testing.T, name string, part func(string) (*int, error), input string, want int) {
	t.Helper()
	got, err := part(input)
	if err != nil || *got != want {
		t.Errorf("%s = %v, %v; want %d", name, got, err, want)
	}
}

func checkGrid(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("grid:\n%s\nwant:\n%s", got, want)
	}
}

func TestExample1(t *testing.T) {
	checkGrid(t, show(t, example1, deduce), "F-7#F7\nL.....\nF..JF.\nL..7..\nF.....\nL-J#LJ")
	checkGrid(t, show(t, example1, repair), "F-7#F7\nL7|FJ|\nFJLJFJ\nL7F7L7\nFJ|L7|\nL-J#LJ")
	check(t, "Part1", Part1, example1, 290521)
	check(t, "Part2", Part2, example1, 662985)
}

func TestExample2(t *testing.T) {
	check(t, "Part1", Part1, example2, 50104)
}

func TestExample3(t *testing.T) {
	checkGrid(t, show(t, example3, deduce), "F7F-.....7\n|||F..|L..\n..||FJL-..\n...LJF-..J\nL..7#L..-7\n"+
		"F..JF-.F7|\n|F7#L..|||\n|||F...JLJ\n||||..---7\nLJLJL----J")
	checkGrid(t, show(t, example3, repair), "F7F-7F7F-7\n|||FJ||L7|\n||||FJL-J|\n|LJLJF---J\nL--7#L---7\n"+
		"F--JF-7F7|\n|F7#L7||||\n|||F7|LJLJ\n|||||L---7\nLJLJL----J")
	check(t, "Part1", Part1, example3, 1853455)
	check(t, "Part2", Part2, example3, 2663193)
}

func TestTwoSeparateLoopsAreRejected(t *testing.T) {
	if _, err := Part2("F7F7\nLJLJ\n"); err == nil {
		t.Error("expected an error for two separate loops")
	}
}
