# Day 05: Rhythmic Factory

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/5)

## Task (summary)

A fancy microwave has a screen that starts at `0` and a set of unusual buttons (the puzzle input), for example `[9] [*9] [/2] [1->9] [oct] [bksp]`:

| Button | Effect | Example |
|--------|--------|---------|
| `[A]` | Append the digits `A`; if the screen shows `0`, replace it with `A` | 0 → 3 → 33 |
| `[*A]` | Multiply by `A` | 123 → 1353 with `[*11]` |
| `[/A]` | Divide by `A`, rounded down | 118 → 16 → 2 with `[/7]` |
| `[A->B]` | Replace every `A` in the decimal digits with `B` | 101 → 808 with `[1->8]` |
| `[oct]` | Replace the value with the digits of its octal form | 123 → 173 → 255 |
| `[bksp]` | Remove the rightmost digit (one digit left → `0`) | 26 → 2 → 0 |

- **Part 1:** find every number that can be on the screen after **at most three** button presses, and add up the distinct numbers.
- **Part 2:** any number of presses, but the screen shows at most four digits: a button that would make the value larger than 9999 does nothing. Add up every distinct number that can be reached.

The full puzzle text and the examples are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `05/input.txt`.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 5                      # Python, both parts, uses 05/input.txt
cargo run -r -- 5 -p 2               # Rust, only part 2
go run . 5 -o results/day05.txt      # Go, also write the results to a file

cargo test day05                     # Rust example tests
go test ./05                         # Go example tests
```

### How part 1 works

1. **Parse** every `[...]` label in the input into a button: append, multiply, divide, replace, octal or backspace. Unknown labels and `[/0]` are errors.
2. **Press**: one function computes the new screen value from the current value and a button. Append, replace and octal work on the decimal digits as text and parse the result back into a number, so leading zeros disappear (`[0->3]` on `0` gives `3`).
3. **Breadth-first search**: start with the set `{0}`. In each of the three rounds, press every button on every value that was **new** in the previous round, and keep the results that weren't seen before. A value seen earlier was reached with fewer presses, so its successors are already covered.
4. **Sum** all values seen, including the starting `0`.

**Example check:** the buttons `[9] [*9] [/2] [1->9] [oct] [bksp]` reach exactly the 22 numbers listed in the task, which add up to **4268**. That list, the sum and each button example from the table above are unit tests in Rust and Go.

**Complexity:** with `b` buttons, at most `1 + b + b² + b³` values. The input has 9 buttons, so at most 820 values: well under a millisecond in all three languages.

### How part 2 works

Part 2 uses the same `reachable` function with two different arguments: no press limit, and a value limit of 9999.

- **Value limit:** a result above 9999 is dropped. The button does nothing, so the screen keeps a value that is already in the set.
- **No press limit:** the search keeps going until a round finds no new values. Every value is between 0 and 9999, so this ends after at most 10,000 values.
- **Overflow:** Rust and Go use 64-bit numbers. A result too large for them (e.g. a long multiply or a replace that adds many digits) is above 9999 anyway, so it is dropped as well. In part 1, which has no value limit, such an overflow is an error instead of a silently wrong answer.

My puzzle input reaches 8,620 of the 10,000 possible values.

**Example check:** the example buttons reach numbers that add up to **35332647**. That, and the task's `[*2]` example (4096 → 8192, then no change), are unit tests in Rust and Go.

| Language | Time for part 2 |
|----------|-----------------|
| Python | ~17 ms |
| Rust | ~4 ms |
| Go | ~3 ms |

### Answers

| Part | Answer |
|------|--------|
| 1 | 17676 |
| 2 | 40180768 |
