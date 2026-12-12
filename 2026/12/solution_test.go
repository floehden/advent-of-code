package day12

import (
	"os"
	"testing"
)

func readExample(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("example.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestExampleRoomDistances(t *testing.T) {
	_, rooms, err := parse(readExample(t))
	if err != nil {
		t.Fatal(err)
	}
	// Room T: W to E is 6 steps (around the wall in the middle).
	if got := roomDistances(rooms['T'].maze)[west][east]; got != 6 {
		t.Errorf("room T, W to E = %d; want 6", got)
	}
	// Room 9: every door is a dead end.
	nine := roomDistances(rooms['9'].maze)
	for p := range 4 {
		for q := range 4 {
			if p != q && nine[p][q] != inf {
				t.Errorf("room 9, door %d to %d = %d; want not connected", p, q, nine[p][q])
			}
		}
	}
}

func TestExampleWithoutExpansion(t *testing.T) {
	n, rooms, err := parse(readExample(t))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := fewestSteps(n, rooms, 0); err != nil || got != 40 {
		t.Errorf("fewestSteps(0 expansions) = %d, %v; want 40", got, err)
	}
}

func TestExamplePart1(t *testing.T) {
	got, err := Part1(readExample(t))
	if err != nil || *got != 19472200 {
		t.Errorf("Part1 = %v, %v; want 19472200", got, err)
	}
}

func TestShortcutCheckRejectsOpenRooms(t *testing.T) {
	// An open 3x3 room: after one expansion, the corner rooms' doors on the
	// block's edge connect to other edge doors, so the shortcut isn't exact.
	open := "Room \"T\":\n\nTTT\nTTT\nTTT\n\n#.#\n...\n#.#\n"
	n, rooms, err := parse(open)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := fewestSteps(n, rooms, 0); err != nil || got != 8 {
		t.Errorf("fewestSteps(0) = %d, %v; want 8", got, err)
	}
	if _, err := fewestSteps(n, rooms, 1); err == nil {
		t.Error("fewestSteps(1): want an error")
	}
}
