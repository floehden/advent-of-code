package day08

import "testing"

func TestExampleSteps(t *testing.T) {
	// After 11 steps, the example string from the task.
	letters, err := extend("abcde", 71)
	want := "abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc"
	if err != nil || string(letters) != want {
		t.Errorf("extend = %q, %v; want %q", letters, err, want)
	}
}

func TestExamplePart1(t *testing.T) {
	got, err := Part1("Seed: abcde\nPassword start: 60\nPassword length: 8")
	if err != nil || *got != "dceacbed" {
		t.Errorf("Part1 = %v, %v; want dceacbed", got, err)
	}
}

func TestLetterAtMatchesExtend(t *testing.T) {
	for _, seed := range []string{"abcde", "ab", "kpscdgjf"} {
		full, err := extend(seed, 5000)
		if err != nil {
			t.Fatal(err)
		}
		for p, c := range full {
			if got := letterAt(seed, p); got != c {
				t.Fatalf("letterAt(%q, %d) = %c; want %c", seed, p, got, c)
			}
		}
	}
}

func TestExamplePart2(t *testing.T) {
	got, err := Part2("Seed: abcde\nPassword start: 60\nPassword length: 8")
	if err != nil || *got != "edebcaac" {
		t.Errorf("Part2 = %v, %v; want edebcaac", got, err)
	}
}
