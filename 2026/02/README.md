# Day 02: Fulminating Farmland

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/2)

## Task (summary)

A robot drives along an endless row of waypoints. Their colours repeat in the fixed cycle `r o y g b v` (red, orange, yellow, green, blue, violet). The robot starts on a red waypoint. The puzzle input is its program: a string of colour letters. For each letter, the robot drives forward to the **next** waypoint of that colour. That is a distance of 1 to 6, and the same colour again means a full lap of 6.

- **Part 1:** run the program in the given order and add up the total distance travelled.
- **Part 2:** the letters may be reordered. Before each move, pick the remaining letter that makes the robot drive the furthest. Add up the total distance of this greedy order.

The full puzzle text and the worked examples are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `02/input.txt`.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 2                      # Python, both parts, uses 02/input.txt
cargo run -r -- 2 -p 2               # Rust, only part 2
go run . 2 -o results/day02.txt      # Go, also write the results to a file

cargo test day02                     # Rust example tests
go test ./02                         # Go example tests
```

All three languages use the same algorithm, described below.

### How part 1 works

The waypoint line repeats every 6 waypoints, so the absolute position on the line does not matter. Only the **color index** of the current waypoint matters (`r=0, o=1, y=2, g=3, b=4, v=5`).

1. **Parse** – all whitespace is removed and the program is checked to contain only `roygbv`.
2. **Step** – the distance from the current color index `p` to the next waypoint of color `t` is

   ```python
   (t - p - 1) % 6 + 1
   ```

   This always gives a value from 1 to 6. The `- 1 … + 1` shift makes "same color" give 6 (a full cycle) instead of 0, because the robot must move to the *next* waypoint of that color.

   In Rust and Go, `%` can return a negative result (Rust: the indices are unsigned, so subtracting could even underflow), so both add 6 first: `(t + 6 - p - 1) % 6 + 1`.
3. **Sum** – starting at red (`p = 0`), each step's distance is added to the total, and `p` becomes the target color's index.

Example `obbvb`: r→o = 1, o→b = 3, b→b = 6, b→v = 1, v→b = 5, total **16**.

**Example check:** `obbvb` → 16, `roygbv` → 11, `vbgyor` → 30, `vvvvvv` → 35, all as in the task.

**Complexity:** O(n) for a program of length n, constant memory.

### How part 2 works

The order of the program no longer matters, only **how many** of each color there are. So the program is turned into a count per color.

Because of the step formula, the distance from color index `p` is largest for the same color and then drops by one for each color *before* it in the cycle:

| Target color | `p` | `p-1` | `p-2` | `p-3` | `p-4` | `p-5` |
|--------------|-----|-------|-------|-------|-------|-------|
| Distance     | 6   | 5     | 4     | 3     | 2     | 1     |

So the greedy rule from the task is: from the current color, look at `p, p-1, p-2, …` (wrapping around) and take the first color that still has instructions left. Its distance is added to the total (same `step()` function as part 1), its count goes down by one, and the robot is now on that color. This repeats until all instructions are used.

Example `rybryb` (counts r=2, y=2, b=2), starting on red:

| At | Pick | Distance | Why |
|----|------|----------|-----|
| r | r | 6 | same color available |
| r | r | 6 | same color available |
| r | b | 4 | no r left; v not in program; b is next |
| b | b | 6 | same color available |
| b | y | 4 | no b, g left; y is next |
| y | y | 6 | same color available |

Total **32**.

**Example check:** `rybryb` → 32, `vrvbvg` → 33, `groovyyoyo` → 55, `roygbvroygbvroygbv` → 103, all as in the task.

**Complexity:** O(n) for a program of length n; each step checks at most 6 colors.

### Answers

| Part | Answer |
|------|--------|
| 1 | 3895 |
| 2 | 6337 |
