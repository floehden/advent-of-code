package day07

import "testing"

const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func TestExamplePart1(t *testing.T) {
	got, err := Part1(example)
	if err != nil || *got != "10185,13797" {
		t.Errorf("Part1 = %v, %v; want 10185,13797", got, err)
	}
}

func TestExampleIntermediatePoints(t *testing.T) {
	rules, err := parse(example)
	if err != nil {
		t.Fatal(err)
	}
	known, err := resolve(rules)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]point{"B": {10623, 13546}, "D": {10501, 13717}, "C": {10410, 13777}}
	for name, p := range want {
		if known[name] != p {
			t.Errorf("%s = %v; want %v", name, known[name], p)
		}
	}
	if _, found := known["G"]; found {
		t.Error("G depends on the undefined H and should stay unknown")
	}
}

func TestLinearSolverMatchesExample(t *testing.T) {
	rules, err := parse(example)
	if err != nil {
		t.Fatal(err)
	}
	if p, err := locate(rules, "SHOVEL"); err != nil || p != (point{10185, 13797}) {
		t.Errorf("locate(SHOVEL) = %v, %v; want {10185 13797}", p, err)
	}
	if _, err := locate(rules, "G"); err == nil {
		t.Error("G depends on the undefined H and should not be locatable")
	}
}

func TestPart2NeedsSimultaneousEquations(t *testing.T) {
	// X = (A + Y) / 2 and Y = X + (4, 2): neither rule can be applied on its
	// own, but together they give X = A + (4, 2).
	input := "A is at 10,20\nX is between A and Y\nY is +4,+2 from X"
	rules, _ := parse(input)
	if known, _ := resolve(rules); known["X"] != (point{}) {
		t.Errorf("step-by-step resolve should not find X, got %v", known["X"])
	}
	got, err := Part2(input)
	if err != nil || *got != "14,22" {
		t.Errorf("Part2 = %v, %v; want 14,22", got, err)
	}
}
