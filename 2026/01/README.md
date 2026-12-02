# Day 01: Dusty Shed

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/1)

## Task (summary)

The puzzle input is a list of container IDs, one integer per line. The same ID can appear many times.

- **Part 1:** find the three IDs that appear **most often** and multiply them together.
- **Part 2:** find the three IDs that appear **least often** and multiply them together.

The full puzzle text and the example list are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `01/input.txt`.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 1                      # Python, both parts, uses 01/input.txt
cargo run -r -- 1 -p 2               # Rust, only part 2
go run . 1 -o results/day01.txt      # Go, also write the results to a file

cargo test day01                     # Rust example tests
go test ./01                         # Go example tests
```

### How it works

Both parts ask the same question from opposite ends: how often does each ID appear?

1. **Parse** – the input is one integer per line, turned into a list of integers.
2. **Count** – count how often each ID appears.
3. **Rank** – the `(ID, count)` pairs are sorted by count, descending for part 1 (most common) and ascending for part 2 (least common).
4. **Multiply** – the first three IDs of that ranking are multiplied.

Both parts use one shared function, `product_of_extremes` (Go: `productOfExtremes`); `part1` and `part2` only set the direction.

The three languages use the same algorithm with their own tools:

| Step | Python | Rust | Go |
|------|--------|------|----|
| Count | `collections.Counter` | `HashMap<u64, usize>` | `map[int]int` |
| Rank | `sorted(..., reverse=...)` | `Vec::sort_by` | `sort.Slice` |
| Multiply | `math.prod` | `Iterator::product` | loop |
| Error | `ValueError` | `Err(String)` | `error` |

**Ties:** if the 3rd and 4th IDs in the ranking appear equally often, "the three most/least common" is not well defined. Instead of silently picking one, the code raises an error naming the tied IDs. The real input has no such tie.

**Example check:** the sample list from the task gives `186276` (57 · 43 · 76) for part 1 and `193050` (55 · 45 · 78) for part 2.

**Complexity:** O(n) to count plus O(k log k) to sort the k distinct IDs. That is negligible here (under 1 ms).

### Answers

| Part | Answer |
|------|--------|
| 1 | 100387260 |
| 2 | 259561484 |