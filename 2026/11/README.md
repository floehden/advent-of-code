# Day 11: Sprawling Warehouse

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/11)

## Task (summary)

The puzzle input is a program for a computer with a single register, the accumulator `acc`. There are two instructions:

| Instruction | Effect | Example |
|-------------|--------|---------|
| `acc = acc + X` | add `X` | 11 → 8 with `acc = acc + -3` |
| `acc = X - acc` | subtract the accumulator from `X` | 8 → 85 with `acc = 93 - acc` |

Each instruction may end with a condition, `if acc < Y` or `if acc > Y`. It then only runs when the condition holds: `acc = acc + 10 if acc < 100` turns 90 into 100, and leaves 100 unchanged.

- **Part 1:** start with the accumulator at item number **2026**, run every instruction once from top to bottom, and report the final accumulator (the location ID).
- **Part 2:** the program really works the other way round: it takes a **location ID** (any integer, even negative) and returns an item number. Count every location ID that gives item **2026**.

The full puzzle text and the examples are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `11/input.txt`. Mine has 185 instructions with numbers up to about 7·10¹³.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 11                     # Python, both parts, uses 11/input.txt
cargo run -r -- 11 -p 2              # Rust, only part 2
go run . 11 -o results/day11.txt     # Go, also write the results to a file

cargo test day11                     # Rust example tests
go test ./11                         # Go example tests
```

### How part 1 works

1. **Parse** each line into an operation (`acc + X` or `X - acc`) and an optional condition (`< Y` or `> Y`). Any other line is an error.
2. **Run**: start with `acc = 2026` and go through the instructions once, in order. An instruction whose condition doesn't hold is skipped.

There are no jumps or loops, so the program always ends after 185 steps.

**Number size:** the input's numbers go up to about 7·10¹³, far below the 64-bit limit of about 9.2·10¹⁸. Python's integers have no limit. Rust and Go use 64-bit integers with an overflow check, so an overflow would be an error, not a wrong answer.

**Example check:** the example program turns 2026 into **3545**. That, the two instruction examples from the table above, and a test that an unknown instruction is rejected are unit tests in Rust and Go.

### How part 2 works

Trying every integer is impossible, and so is going backwards one value at a time: each instruction can have two values that lead to the same result (one where it ran and one where it was skipped), so the set of values doubles again and again. My answer is about 1.3·10¹⁴.

Instead, the code keeps a **count for every accumulator value**: how many starting values lead to it. These counts form a step function, stored as a short list of pieces `(lo, hi, count)`: every value from `lo` to `hi` has that count.

1. **Start:** before the first instruction, every integer has count 1: one piece from −∞ to +∞.
2. **Each instruction** splits every piece at its condition bound:
   - the part where the condition fails stays where it is;
   - the part where it holds moves: `acc + X` shifts it by `X`, `X − acc` mirrors it around `X/2`.

   Moved and staying parts can overlap; there the counts add up. That is where a value gets more than one starting value.
3. **Answer:** after the last instruction, the count at 2026.

Example: before `acc = 4773 - acc if acc > 2385`, values up to 2385 stay, and the values above 2385 are mirrored onto 2387 and below (`4773 − 2386 = 2387`). Where they land on values that stayed, each value now has two starting values.

**Why it stays small:** each instruction adds at most two new breakpoints (the condition bound and its moved copy), and pieces with equal counts next to each other are merged. My input never needs more than 133 pieces (see the timings below).

**Number size:** Rust and Go use 64-bit integers, so "infinity" is 2⁶². The code checks that the program's numbers add up to at most 2⁶⁰, so real breakpoints stay far away from the infinite ends. Counts can double at every mirror, so adding them is checked for overflow too.

**Example check:** the example has exactly **40** location IDs that give 2026. Three unit tests in Rust and Go check this:
- part 2 on the example gives 40;
- trying every start value from −30,000 to 30,000 finds exactly the 40 locations listed in the task;
- for 55 other outputs, the piece counts match trying every start value. Going backwards, each instruction moves a value by at most |X|, and the example's |X| add up to 22,821. So the range contains every solution.

**Cross-check:** before writing the solution, I compared the method with trying every start value on 300 random small programs (once, in Python): no differences.

| Language | Time for part 2 |
|----------|-----------------|
| Python | ~57 ms |
| Rust | ~2 ms |
| Go | ~3 ms |

### Answers

| Part | Answer |
|------|--------|
| 1 | 20182272 |
| 2 | 128266980259392 |
