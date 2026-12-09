# Day 09: Peaceful Parlor

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/9)

## Task (summary)

The input is a grid that sketches a circuit board:
- `#` is an obstruction.
- `|`, `-`, `F`, `7`, `L` and `J` are traces that connect two of the four neighbours: vertical, horizontal, or one of the four corners.
- `.` is a damaged trace whose shape is unknown.

Every non-obstruction tile is a trace that connects in **exactly two** directions. A connection must be matched by the neighbour, so a trace can never point at the border or at an obstruction.

- **Part 1:** deduce the shapes of as many damaged traces as possible. Each trace has a base print time (`|` 2, `-` 3, `F` 5, `7` 7, `L` 11, `J` 13), multiplied by `1 + row + 1000 · column` (0-based). Sum this over all known and deduced traces; undeducible tiles count 0.
- **Part 2:** the extra rule is that all traces together must form **one single closed loop**. That fixes every damaged tile. Sum the print time of the whole repaired board.

The full puzzle text and the examples are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `09/input.txt`. It's a 140×140 grid.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 9                      # Python, uses 09/input.txt
cargo run -r -- 9                    # Rust
go run . 9 -o results/day09.txt      # Go, also write the results to a file

cargo test day09                     # Rust example tests
go test ./09                         # Go example tests
```

### How part 1 works

Both parts share one engine. The key idea is to reason about the **sides between tiles** instead of the tiles themselves. Two neighbouring tiles share one side. That side is either a connection or not, for both tiles at once. Each side starts as **unknown**, then becomes **yes** or **no**.

1. **Fixed facts:**
   - Sides at the border or next to `#` are **no**.
   - A known trace sets its four sides: for example, `F` is yes right and down, and no up and left.
2. **Propagate** with a work queue. Each time a side changes, both tiles next to it are rechecked. A trace needs exactly two yes sides, so:
   - **two yes** → its remaining unknown sides are no;
   - **yes + unknown = 2** → its unknown sides are all yes.
3. **Read off shapes:** a tile whose four sides are all known has exactly two yes sides, and those two sides name its shape.
4. **Sum** the print times of all traces, given and deduced.

Because a side is shared, a deduction for one tile immediately informs its neighbour. That's how the chain in the example works: the top-left corner becomes `F`, the tile left of `#` becomes `7`, and the tile between them then has two yes sides and becomes `-`.

If the input is inconsistent, the program reports an error with the row and column. That happens when two tiles disagree about a side, a trace points at the border or at `#`, or a tile can no longer get exactly two connections.

### How part 2 works

Part 2 uses the same engine (`single_loop` switch) with **one extra rule**: a side may only close a loop if that loop contains **every** trace. Any smaller loop would leave other traces outside it, so it can never be part of a single circuit.

To check this cheaply, the code keeps track of the paths formed by "yes" sides. For each path end it stores the **other end** and the **path length**.
- **A side becomes yes:** two paths `…a` and `b…` are joined. Their far ends become partners and the lengths add up.
- **Loop check:** if `a` and `b` are already the two ends of the same path, this side closes a loop. That's only allowed when its length equals the number of traces; otherwise it's an error.
- **Forbidden side:** after joining, the side directly between the two new ends would close a too-small loop, so it is set to **no**. This is often what unlocks further deductions.

This rule is enough for the whole board. The propagation decides every side **without guessing**, both in the examples and in the 140×140 input, so the solution is unique. The program then checks that every side is decided and that the loop was closed. If the rules ever left sides open, it would report how many instead of guessing.

**Example checks:** the Rust and Go tests check all three examples.
- For the two larger examples, they compare the complete grids from both parts with the ones from the puzzle, and check the totals 290521 / 1853455 (part 1) and 662985 / 2663193 (part 2).
- For the small ring, they check the part 1 total 50104.
- One more test makes sure that two separate loops are rejected in part 2.

The Python version matches the same examples.

**Complexity:** each side changes at most once. Each change rechecks two tiles and, in part 2, does a constant-time path join, so both parts are O(rows × columns). For the 140×140 input that's a few ms in Rust and Go and about 45 ms in Python per part.

### Answers

| Part | Answer |
|------|--------|
| 1 | 8055099007 |
| 2 | 8729634752 |
