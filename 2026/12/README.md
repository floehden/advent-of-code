# Day 12: Unfathomable Workshop

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/12)

## Task (summary)

The puzzle input describes room types. Each room has a one-character name and two square diagrams of the same size:

- a **template**: a grid of room names (recursive mode);
- a **maze** of walls `#` and floor `.` (mundane mode), with exactly one door in the middle of each of its four sides.

The workshop starts as room `T`'s template. One **expansion** replaces every name in the map with that room's template. After **8 expansions**, every name is replaced by its maze. Then find the fewest steps (up, down, left, right) from any open cell in the leftmost column to any open cell in the rightmost column.

- **Part 1:** that number of steps.
- **Part 2:** there is no puzzle. The last star is given for having all other stars; you collect it with the link at the end of the puzzle page. The code prints a note instead of an answer.

The full puzzle text and the examples are on the website. The example's rooms are in [example.txt](./example.txt) (used by the tests).

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `12/input.txt`. Mine has 36 room types with 19×19 templates and 19×19 mazes. After 8 expansions the map would be 19¹⁰ ≈ 6·10¹² cells wide, far too large to build.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 12                     # Python, both parts, uses 12/input.txt
cargo run -r -- 12 -p 1              # Rust, only part 1 (part 2 has no puzzle)
go run . 12 -o results/day12.txt     # Go, also write the results to a file

cargo test day12                     # Rust example tests
go test ./12                         # Go example tests
```

### How part 1 works

**Rooms as four doors.** Every maze is wall on its outer edge except one door in the middle of each side (the code checks this). So a room can be summed up by the steps between its four doors inside the maze, found with a BFS. Neighbouring rooms' doors face each other, 1 step apart. Many doors are dead ends: in the example, room `9` connects none of its doors.

**Blocks.** A *block* of level `k` is a room type expanded `k` times: level 0 is the maze itself, level `k` is the template filled with level `k−1` blocks. The workshop is `T`'s template filled with level-8 blocks.

**The shortcut.** Every block is summed up like a room: by the steps between the four doors **in the middle of its sides**. For level `k`, the code runs a Dijkstra search over the template's 19×19 sub-blocks and their middle doors (with the level `k−1` distances inside each sub-block, and 1 step between facing doors), from each middle door to the other three. That is 36 room types × 8 levels × 4 searches over 1,444 doors each.

**The answer:** the same search over `T`'s template with level-8 blocks, starting at the left middle door of every left-column block and ending at the right middle door of any right-column block.

### Why the shortcut is exact

A block's side has many doors, not just the middle one. A path may only cross between blocks at middle doors if the other doors never help. Call a door on a block's edge **useful** if, inside the block, it connects to another door on the block's edge. A path that enters a block through a door that isn't useful has to come back out the same way, so a shortest path never does that.

- If a door is useful in a block, it is also useful in the sub-block it belongs to: the path to the other edge door has to leave that sub-block somewhere.
- Rooms (level 0) only have middle doors.
- So if only middle doors are useful at level `k−1`, the only doors that could be useful at level `k` are the middle doors of the edge sub-blocks. The code checks, for every room type and level, that none of them except the one in the middle of the side connects to another edge door.

If that holds at every level, every crossing between blocks happens at middle doors, at every level, and the middle-door distances are exact. The start and end follow from the same argument: a start cell has to be useful, so it is the left middle door of a left-column block.

The check passes for my input and the example at every level. If it ever failed, the code reports an error rather than a possibly wrong answer. A test makes sure it does fail for an open 3×3 room.

**How I checked it:**
- **Exact search for small levels.** Before writing the solution, a Dijkstra over every (room, door) of the expanded map, without any shortcut, gave the same answers as the shortcut: example levels 0–6 (40, 222, 1168, 6006, 30520, 154062, 774688) and my input's levels 0–2 (1216, 38780, 1175370). Level 2 of my input already took 41 million steps and 93 seconds in Python; level 8 is out of reach that way.
- **Example:** the shortcut gives **40** without expansion and **19472200** after 8 expansions, both as in the task. Both are unit tests in Rust and Go, plus the door distances of two example rooms.

| Language | Time for part 1 |
|----------|-----------------|
| Python | ~0.8 s |
| Rust | ~65 ms |
| Go | ~150 ms |

### Answers

| Part | Answer |
|------|--------|
| 1 | 907931040455146 |
| 2 | – (free star) |
