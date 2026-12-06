# Day 06: Obscured Airfield

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/6)

## Task (summary)

A new airfield lighting system is a square grid of lights. Each light is wired to its orthogonal neighbours. The puzzle input lists the wires: each line is a light ID, a dash, and a comma-separated list of the lights it is connected to, e.g. `5-7,6,2`. Wires go both ways, and a wire may be listed on only one of its two lights.

The example unfolds into this grid:

```text
4--9--2
|  |  |
1--6--5
|  |  |
3--8--7
```

- **Part 1:** find the ID of the light exactly in the middle of the grid (`6` in the example).
- **Part 2:** wires all have the same length, so the grid only needs to be oriented. Rotate and flip it so that lights 1, 2 and 3 land on given coordinates (47,30, 29,59 and 56,35), then report the coordinates of light 2026 as `x,y`.

The full puzzle text and the examples are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `06/input.txt`.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 6                      # Python, both parts, uses 06/input.txt
cargo run -r -- 6 -p 2               # Rust, only part 2
go run . 6 -o results/day06.txt      # Go, also write the results to a file

cargo test day06                     # Rust example tests
go test ./06                         # Go example tests
```

### Laying out the grid

Both parts first turn the wire list into a position for every light. Only distances along the wires are needed:

1. **Parse** the lines into an undirected graph: every wire is added in both directions. Lights that only appear on the right side of a dash are added too.
2. **Check the size**: the number of lights must be a square `n²`.
3. **Find the corners**: they are the only lights with exactly 2 wires (edge lights have 3, inner lights 4).
4. **Pick two corners on the same edge**: corner `A` is the smallest corner ID and goes at `(0, 0)`. A corner `B` that is `n - 1` wires away from it goes at `(n-1, 0)`. The fourth corner, opposite `A`, is `2(n-1)` away.
5. **Breadth-first search** from `A` and from `B` gives the fewest wires to every light. In a grid that is the x difference plus the y difference, so a light at `(x, y)` has

   ```text
   dist_A = x + y
   dist_B = (n-1-x) + y
   ```

   which gives `x = (dist_A − dist_B + n − 1) / 2` and `y = dist_A − x`.
6. **Check** that every light got its own position inside the grid and that every wire joins two neighbouring positions. Otherwise the input is not a square grid, and the code reports an error.

The result is the real grid up to rotation and reflection: which corner ends up at `(0, 0)` depends on the IDs, not on the real orientation.

### How part 1 works

Rotating or flipping the grid doesn't move the middle light, so the layout is enough: the answer is the light at `((n-1)/2, (n-1)/2)`. An even `n` has no single middle light and gives an error.

In the example, `n = 3`, and light `6` is at `(1, 1)`.

**Example check:** the example gives **6**. The distances from corner `4`, the layout of the example and a test that a 2×2 grid is rejected are unit tests in Rust and Go.

**Cross-check:** for my input, the middle light is also the only light from which every other light is at most `n - 1` wires away (checked once in Python, not part of the solution).

### How part 2 works

The real position of each light is the layout position, rotated or flipped, then moved:

```text
position = anchor_1 + M · (grid_light − grid_1)
```

`grid_1` is light 1's layout position, `anchor_1` its required coordinates, and `M` one of the 8 rotations and reflections of a square (each a 2×2 matrix with entries 0, 1 and −1). Light 1 is in place for every `M`, so the code tries all 8 and keeps those that also put lights 2 and 3 in place. Then it applies that `M` to light 2026.

Two checks protect against wrong answers:

- If no `M` fits, the anchors aren't 1 apart per wire (e.g. a different spacing), and the code reports an error.
- If lights 1, 2 and 3 were on one straight line, a reflection across that line would fit too. Then the matching orientations must agree on where the target light goes, or the code reports an error.

For my input, only a 180° rotation fits: light 1 is at `(13, 36)` in the layout and light 2026 at `(32, 13)`. The difference `(19, −23)` turned by 180° is `(−19, 23)`, and `(47, 30) + (−19, 23) = (28, 53)`.

**Example check:** with lights 1, 2 and 3 at 11,20, 10,22 and 12,20, light 7 ends up at **12,22**, as in the task. It is a unit test in Rust and Go.

**Complexity:** two breadth-first searches over the 41×41 grid (1,681 lights) for the layout, then 8 orientations to try. Each part takes a few milliseconds in all three languages.

### Answers

| Part | Answer |
|------|--------|
| 1 | 1552 |
| 2 | 28,53 |
