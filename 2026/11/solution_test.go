package day11

import (
	"slices"
	"testing"
)

const example = `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`

func mustRun(t *testing.T, source string, acc int64) int64 {
	t.Helper()
	program, err := parse(source)
	if err != nil {
		t.Fatal(err)
	}
	result, err := run(program, acc)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestInstructionExamples(t *testing.T) {
	if got := mustRun(t, "acc = acc + -3", 11); got != 8 {
		t.Errorf("11 + -3 = %d; want 8", got)
	}
	if got := mustRun(t, "acc = acc + -3\nacc = 93 - acc", 11); got != 85 {
		t.Errorf("93 - 8 = %d; want 85", got)
	}
	if got := mustRun(t, "acc = acc + 10 if acc < 100", 90); got != 100 {
		t.Errorf("90 + 10 if < 100 = %d; want 100", got)
	}
	if got := mustRun(t, "acc = acc + 10 if acc < 100", 100); got != 100 {
		t.Errorf("second run = %d; want 100 (does nothing)", got)
	}
}

func TestExamplePart1(t *testing.T) {
	got, err := Part1(example)
	if err != nil || *got != 3545 {
		t.Errorf("Part1 = %v, %v; want 3545", got, err)
	}
}

func TestUnknownInstruction(t *testing.T) {
	if _, err := parse("acc = acc * 2"); err == nil {
		t.Error("parse(acc = acc * 2): want an error")
	}
}

func TestExamplePart2(t *testing.T) {
	got, err := Part2(example)
	if err != nil || *got != 40 {
		t.Errorf("Part2 = %v, %v; want 40", got, err)
	}
}

func TestExamplePart2Locations(t *testing.T) {
	// The 40 locations from the task are exactly the ones that give 2026
	// (the range covers every possible solution, see below).
	program, err := parse(example)
	if err != nil {
		t.Fatal(err)
	}
	var found []int64
	for v := int64(-30_000); v < 30_000; v++ {
		if out, err := run(program, v); err == nil && out == item {
			found = append(found, v)
		}
	}
	want := []int64{412, 415, 416, 421, 422, 423, 424, 429, 430, 433, 438, 441, 442, 447, 448, 449, 450,
		455, 456, 459, 460, 463, 464, 469, 470, 471, 472, 477, 478, 481, 486, 489, 490, 495,
		496, 497, 498, 503, 504, 507}
	if !slices.Equal(found, want) {
		t.Errorf("locations = %v; want %v", found, want)
	}
}

func TestCountsMatchBruteForce(t *testing.T) {
	// For outputs near the example's, countInputs agrees with trying all
	// starting values. Going backwards, each instruction moves a value by at
	// most |X|; the example's |X| add up to 22,821, so every solution for an
	// output below 4,000 lies inside -30,000..30,000.
	program, err := parse(example)
	if err != nil {
		t.Fatal(err)
	}
	brute := map[int64]uint64{}
	for v := int64(-30_000); v < 30_000; v++ {
		out, _ := run(program, v)
		brute[out]++
	}
	for target := int64(2000); target < 4000; target += 37 {
		if got, err := countInputs(program, target); err != nil || got != brute[target] {
			t.Errorf("countInputs(%d) = %d, %v; want %d", target, got, err, brute[target])
		}
	}
}
