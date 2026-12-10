# Day 10: Icy Expanse

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/10)

## Task (summary)

The input contains several **regions**, separated by blank lines. Each region is a maze:
- `#` is a crystal wall;
- `.` is a path;
- `@` is a robot on a path;
- `S` is a shelter.

One instruction moves one robot a single step up, down, left or right. Robots can't enter walls, and two robots can never stand on the same tile.

- **Part 1:** for each region, find the fewest instructions needed to bring every robot into its own shelter. Multiply these numbers across all regions.
- **Part 2:** "broadcast mode": every instruction goes to **all** robots of a region at once. Each robot moves if it can and otherwise stays put; robots in a shelter leave it if they can move. Find the fewest broadcasts after which all robots are in shelters **at the same time**, and multiply again.

The full puzzle text and the examples are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `10/input.txt`. Mine has 5 regions with 2 to 12 robots each, and exactly as many shelters as robots.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 10                     # Python, uses 10/input.txt
cargo run -r -- 10                   # Rust
go run . 10 -o results/day10.txt     # Go, also write the results to a file

cargo test day10                     # Rust example tests
go test ./10                         # Go example tests
```

### How part 1 works

It looks like a hard multi-robot planning problem, but it isn't:

1. **Distances:** a BFS from every shelter gives the maze distance from each robot to each shelter.
2. **Assignment:** every robot needs its own shelter, so a region needs at least the cost of the cheapest **assignment** of robots to distinct shelters. That's a DP over subsets of shelters: `best[mask]` is the cheapest way to place the first `popcount(mask)` robots on the shelters in `mask`, and robot `i` tries every free shelter. With up to 12 shelters that's only 4096 masks.
3. **Product** over all regions.

**Why blocking doesn't matter:** robots are interchangeable, because it only matters *that* every shelter gets a robot, not *which* one. Suppose robot A's shortest path is blocked by robot B. Then B continues to A's destination and A takes over B's remaining route. Each of them is now on a shortest path through the tile where they met, and the total length stays the same. So the assignment cost isn't just a lower bound, it can actually be reached.

**Verified anyway:** to be sure, I ran an exact search over all robots' joint positions. It was an A* search with the assignment cost as its heuristic, and it tracked collisions. For all three example regions and all five regions of my input, it found a collision-free plan of exactly the assignment cost. That exploration code isn't part of the solution.

**Example check:** the unit tests check the three example regions (28, 36, 48) and the product 48384.

**Complexity:** one BFS per shelter, O(shelters · tiles), plus the subset DP, O(2^shelters · shelters). The whole input takes well under a millisecond in Rust and Go and about 5 ms in Python.

### How part 2 works

In every region (examples and input), each robot sits in its **own walled compartment** with exactly one shelter. The code checks this, so robots never meet and collisions can't happen. What makes it hard is that all robots get the same instructions.

**Each robot is a small automaton:** its tiles are the states, and the four moves are the inputs. A move into a wall keeps the state. We need the **shortest instruction sequence that leaves every automaton in a shelter**. In principle that's a BFS over the joint positions of all robots, but the state space explodes. My input has a region with 12 robots × 17 tiles, and a plain BFS gave up at over 4 million states after only 18 steps. Building the intersection automaton and minimizing it after each robot didn't help either: the products were already minimal and grew by about 30× per robot.

**What works: A\* with a pair heuristic.**
1. **Pair tables.** For every **pair** of robots, a backward BFS over all their joint positions gives the exact number of broadcasts needed to get *these two* into shelters at the same time. It starts from all (shelter, shelter) pairs, and the predecessors come from each robot's reverse moves (`back[d][x]`).
2. **Heuristic.** The full group needs at least as many broadcasts as its hardest pair, so `h = max over all pairs`. A pair that can never finish together cuts that state off completely.
3. **A\*** over the joint positions with this heuristic. Ties go to the deeper state.

The heuristic is **consistent**: one broadcast changes each pair value by at most 1, so the first goal state popped from the queue is optimal.

The pair heuristic is very sharp here. For example, the 12-robot region needs only 272 expansions instead of millions of states. The most expensive part is the pair table for the region with two large compartments (1151 tiles each, about 1.3 million pairs).

**Example check:** the unit tests check the three example regions (21, 16, 34) and the product 11424.

**Complexity:** pair tables take O(pairs · tiles² · 4); the A* search is tiny in practice. The whole input takes about 45 ms in Rust, 100 ms in Go and 0.5 s in Python.

### Answers

| Part | Answer |
|------|--------|
| 1 | 34741923840 |
| 2 | 801472512 |
