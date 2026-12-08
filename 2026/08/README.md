# Day 08: Word Pass

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/8)

## Task (summary)

The puzzle input has three lines: a short **seed** of letters, a **password start** position and a **password length**.

The seed is grown into a much longer string, one step at a time. In **step N** (starting at 1), take the N letters that begin at the N-th letter of the string and append them to the end in **reverse order**.

- **Part 1:** grow the string until it reaches the password, then read the password: `length` letters starting at letter `start` (counting from 1).
- **Part 2:** the same, but the start is shifted by 100,000,000,000,000 (10¹⁴), far too long a string to build.

The full puzzle text and the step-by-step example are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `08/input.txt`, e.g.:

```text
Seed: abcde
Password start: 60
Password length: 8
```

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 8                      # Python, uses 08/input.txt
cargo run -r -- 8                    # Rust
go run . 8 -o results/day08.txt      # Go, also write the results to a file

cargo test day08                     # Rust example tests
go test ./08                         # Go example tests
```

### How it works

The literal algorithm (step N appends the letters at 0-based indices `N−1 … 2N−2` in reverse order) is easy, but for part 2 the string would need about 10¹⁴ letters, roughly 100 TB. So the solution never builds the string. Instead it asks, for each password letter, **where it was copied from**:

1. **Which step wrote position `p`?** Before step N the string has `seed + (N−1)N/2` letters. With `x = p − seed`, the step is `N = m + 1`, where `m` is the largest number with `m(m+1)/2 ≤ x`. That's `m = ⌊(√(8x+1) − 1) / 2⌋` (exact integer square root), and the offset inside the step is `k = x − m(m+1)/2`.
2. **Where did it come from?** Step N appends indices `2N−2, 2N−3, …, N−1`, so offset `k` is a copy of index `2N − 2 − k`.
3. **Repeat** until the position is inside the seed, then read the letter.

Each jump goes from roughly `N²/2` back to roughly `2N`, so 10¹⁴ → ~3·10⁷ → ~1.5·10⁴ → … reaches the seed after a handful of jumps. Part 1 uses the same code with offset 0.

The only trap is **off-by-one errors**: the task counts letters from 1, the code from 0. That's why all conversions are written out explicitly in the code.

Each step only reads letters that already exist. Step N needs `2N − 1` letters and has `seed + (N−1)N/2`. The margin only shrinks up to step 3 and grows afterwards, so checking steps 1–3 is enough, and any seed of at least 2 letters works. If a seed is too short, the program reports an error instead of crashing.

Example with seed `abcde`:

| Step | Copies (positions) | Appended | Length after |
|------|--------------------|----------|--------------|
| 1 | `a` (1) | `a` | 6 |
| 2 | `bc` (2–3) | `cb` | 8 |
| 3 | `cde` (3–5) | `edc` | 11 |
| … | … | … | … |
| 11 | 11 letters (11–21) | `ceacbedeacc` | 71 |

After step 11 the string has 71 letters. Letters 60–67 are the password **`dceacbed`**.

For part 2 the example start becomes 100000000000060, and the password is **`edebcaac`**.

**Example checks:** the Rust and Go unit tests cover these:
- the full 71-letter string after step 11;
- both example passwords;
- the trace-back agrees with the literal simulation at every position of a 5000-letter string, for three different seeds.

**Complexity:** each letter needs only a few jumps (the position shrinks to about its square root each time), so a password of length L takes about O(L · log log P). Both parts run in well under a millisecond.

### Answers

| Part | Answer |
|------|--------|
| 1 | sjgdckfjgdpsdcsj |
| 2 | psgcdpskfjjscdps |
