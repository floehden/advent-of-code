# Day 04: Perilous Pier

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/4)

## Task (summary)

The puzzle input is a list of damaged barcodes, one per line. Each barcode is a sequence of the colours `r o y g b v`; a `?` marks a colour that can't be read anymore.

A printer reprints barcodes. You give it a list of colour instructions, and it repeats that list until the barcode has the right length. Every instruction costs money, so the list should be as short as possible. The printed barcode must match every readable colour; positions with `?` may get any colour.

- **Part 1:** for every barcode, find the smallest number of instructions that reproduces it, and add them all up.
- **Part 2:** the line breaks were a mistake: the whole input is **one** long barcode. Join all lines and find the smallest number of instructions for that single barcode.

The full puzzle text and the examples are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `04/input.txt`.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 4                      # Python, both parts, uses 04/input.txt
cargo run -r -- 4 -p 2               # Rust, only part 2
go run . 4 -o results/day04.txt      # Go, also write the results to a file

cargo test day04                     # Rust example tests
go test ./04                         # Go example tests
```

### How part 1 works

With `p` instructions, the printer prints instruction `i mod p` at position `i`. So the question for each barcode is: what is the **smallest period `p`** for which the barcode could be a repeating pattern?

1. **Group positions**: for a given `p`, positions `0, p, 2p, …` all come from instruction 0, positions `1, p+1, 2p+1, …` from instruction 1, and so on.
2. **Check each group**: inside one group, all readable colours must be the same; `?` fits anything. The code fills a `pattern` of length `p`: the first readable colour in a group sets that slot, and any different readable colour later in the same group means `p` doesn't work.
3. **Smallest period**: try `p = 1, 2, 3, …` and take the first that works. `p = length` always works (every position is its own group), so there is always an answer.
4. **Sum** the result over all barcodes.

Examples from the task:

| Barcode | Smallest `p` | Pattern | Why not smaller |
|---------|--------------|---------|-----------------|
| `rgbrgbrgbr` | 3 | `rgb` | `p=1`: r ≠ g; `p=2`: positions 0 and 2 are r and b |
| `?rv` | 2 | `vr` | `p=1`: r ≠ v |
| `??b?????` | 1 | `b` | only one readable colour |
| `???` | 1 | any colour | nothing readable |

The task's example list adds up to 3 + 2 + 5 + 4 + 1 + 1 = **16**.

**Example check:** the six example barcodes and their minimum counts, plus the total of 16, are unit tests in Rust and Go.

**Complexity:** for a barcode of length `n`, at most `n` periods with `n` steps each: O(n²). The barcodes are at most 8 characters long, so all 4,035 together take a few milliseconds.

### How part 2 works

Part 2 is part 1 for a single barcode: all lines are joined without line breaks, and the same `min_instructions` function finds the smallest period. No new algorithm is needed.

The joined barcode is long (20,000 characters, about two thirds of them `?`), and the answer is in the thousands. In the worst case O(n²) would be about 400 million steps. In practice it's much faster: a period that doesn't work usually hits two different colours in the same group long before the end of the barcode, and the check for that period stops right there. Only periods that actually work have to scan the whole barcode.

| Language | Time for part 2 |
|----------|-----------------|
| Python | ~40 ms |
| Rust | ~2 ms |
| Go | ~3 ms |

**Example check:** the 14-line example document from the task joins into one barcode that needs **16** instructions. It is a unit test in Rust and Go.

### Answers

| Part | Answer |
|------|--------|
| 1 | 8142 |
| 2 | 1799 |
