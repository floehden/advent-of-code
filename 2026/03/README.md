# Day 03: Foggy Forest

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/3)

## Task (summary)

The puzzle input is a map of a forest: a grid where `#` is a tree and `.` is open ground.

- **Part 1:** count how many grid-aligned squares (edges parallel to the grid, any size) have a tree on all four corners. Squares may overlap and share trees.
- **Part 2:** the same, but squares may be **rotated** by any angle. Any four trees that form an exact square count.

The full puzzle text and the example maps are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `03/input.txt`.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 3                      # Python, both parts, uses 03/input.txt
cargo run -r -- 3 -p 2               # Rust, only part 2
go run . 3 -o results/day03.txt      # Go, also write the results to a file

cargo test day03                     # Rust example tests
go test ./03                         # Go example tests
```

### How part 1 works

A square is fully defined by its **top edge**: two corners in the same row, `left` and `right`. Its side length is then `side = right - left`, and the other two corners must be exactly `side` rows below, at `(row + side, left)` and `(row + side, right)`.

So instead of trying every possible square, the solution only looks at pairs of trees:

1. **Parse**: read the grid row by row and check that it only contains `#` and `.`.
2. **Collect**: for each row, list the columns that have a tree.
3. **Pair**: for every pair of trees `left < right` in that row, compute `side = right - left`.
4. **Check**: if both cells `side` rows below are trees (and inside the grid), that is one square.

Each square has exactly one top edge, so it is counted exactly once. Overlapping squares and squares that share corners are all found.

Example: in a 5×5 grid full of trees there are 16 squares of side 1, 9 of side 2, 4 of side 3 and 1 of side 4, so **30** in total.

Python uses `itertools.combinations` for the pairs. Rust and Go use two nested loops. Positions outside the grid count as "no tree", so no bounds errors can happen.

**Example check:** five of the example maps from the task are unit tests in Rust and Go, with the expected results 1, 2, 2, 5 and 30.

**Complexity:** for a grid with `R` rows and at most `t` trees per row, O(R · t²) with two lookups per pair. The real map is sparse, so this takes under 2 ms.

### How part 2 works

A rotated square no longer has a "top edge" in the same row, but the idea of building the square from one edge still works.

Walk around a square in a fixed direction. Its four edges are then the **same vector rotated by 90° each time**: `v`, then `v` rotated once, twice, three times.

1. **Pick an edge**: for every pair of trees `a → b`, let `v = b − a = (dr, dc)` (rows down, columns right).
2. **Rotate**: turning `v` by 90° gives `(dc, −dr)`. The other two corners are `b` and `a` moved by that rotated vector:
   - `c = (b.row + dc, b.col − dr)`
   - `d = (a.row + dc, a.col − dr)`
3. **Check**: if `c` and `d` are both trees, `a, b, c, d` is a square.
4. **Count each square once**: of a square's four edge vectors, **exactly one** points right and not up (`dc > 0` and `dr ≥ 0`). The four rotations of a vector land in four different quadrants. So only pairs with `dc > 0, dr ≥ 0` are checked, and every square is found exactly once, through that one edge.

Example: the tilted square with corners `(0,1)`, `(1,4)`, `(4,3)`, `(3,0)`. Its edge `(0,1) → (1,4)` is `v = (1, 3)`, which points right and slightly down, so it is the edge that gets used. Rotated it is `(3, −1)`, giving `(1,4) + (3,−1) = (4,3)` and `(0,1) + (3,−1) = (3,0)`. Both are trees, so it counts as one square.

Grid-aligned squares are included automatically: their top edge has `dr = 0, dc > 0`. That is why part 2 is always at least as large as part 1.

The tree lookups differ by language: Python uses a `set` of coordinates, Rust and Go look into the grid directly, with positions outside the grid counting as "no tree".

**Example check:** five example maps from the task are unit tests in Rust and Go, with expected results 1, 1, 6, 5 and 196 (a full 7×7 grid).

**Complexity:** O(T²) for `T` trees: every pair is looked at once, with two lookups. With 1414 trees that is about 2 million pairs: about 60 ms in Python, about 3 ms in Rust and Go.

### Answers

| Part | Answer |
|------|--------|
| 1 | 343 |
| 2 | 1413 |
