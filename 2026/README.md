# Advent of Code 2026

Solutions in **Python**, **Rust** and **Go**. Each language has one command-line runner with the same arguments and the same output. Each day's folder holds that day's solution in all three languages.

## Requirements

Everything runs in **WSL (Ubuntu)**. Installed versions:

| Language | Version | Installed with | Location |
|----------|---------|----------------|----------|
| Python | 3.15.2 | [uv](https://docs.astral.sh/uv/) (`uv python install 3.15 --default`) | `~/.local/bin/python` |
| Rust | 1.100.1 (edition 2024) | [rustup](https://rustup.rs/) | `~/.cargo/bin` |
| Go | 1.27.4 | official tarball from go.dev | `/usr/local/go/bin` |

Dependencies: Python and Go use only their standard libraries. Rust uses [`clap`](https://crates.io/crates/clap) for argument parsing; Cargo downloads it on the first build.

Updating later:

```bash
uv python upgrade                # Python
rustup update                    # Rust
# Go: download the new tarball from https://go.dev/dl/ and extract it to /usr/local/go
```

## Usage

Open a WSL shell in this `2026` folder. From Windows PowerShell, `wsl` started in this folder opens in it directly. Then run:

```bash
python aoc.py   <day> [-i INPUT] [-o OUTPUT] [-p {1,2}]     # Python
cargo run -r -- <day> [-i INPUT] [-o OUTPUT] [-p {1,2}]     # Rust (-r = release build)
go run .        <day> [-i INPUT] [-o OUTPUT] [-p {1,2}]     # Go
```

You can also run a single command from PowerShell without opening a shell, e.g. `wsl -e bash -lc 'go run . 1'`.

| Argument | Meaning | Default |
|----------|---------|---------|
| `day` | Day number (1–25) | required |
| `-i`, `--input` | Path to the puzzle input | `<day>/input.txt` in the `2026` folder, e.g. `01/input.txt`, from any working directory |
| `-o`, `--output` | File to write the results to. Missing folders are created. | none (prints only) |
| `-p`, `--part` | Run only part 1 or part 2 | both parts |

Examples:

```bash
python aoc.py 1
cargo run -r -- 1 -i 01/example.txt -p 1
go run . 2 -o results/day02.txt
```

Output (identical in all three languages, apart from the times):

```text
Day 01
Part 1: 100387260  (0.12 ms)
Part 2: 259561484  (0.06 ms)
```

### Tests

The examples from each task are unit tests in Rust and Go:

```bash
cargo test           # Rust
go test ./...        # Go
```

## Structure

```text
2026/
├── aoc.py              # Python runner
├── aoc.rs              # Rust runner
├── Cargo.toml          # Rust package (binary "aoc", built from aoc.rs)
├── aoc.go              # Go runner (package main)
├── go.mod              # Go module "aoc2026"
├── README.md
└── 01/
    ├── README.md           # task, explanation and answers
    ├── input.txt           # puzzle input (not in git)
    ├── solution.py         # part1(text), part2(text)
    ├── solution.rs         # part1(input), part2(input) + tests
    ├── solution.go         # package day01: Part1(input), Part2(input)
    └── solution_test.go    # Go tests
```

Each language ignores the other languages' files, so they can share a folder.

## How the runners work

All three do the same steps:

1. Turn the day number into a folder name (`1` → `01`).
2. Find that day's solution.
3. Read the input file and pass the raw text to part 1 and part 2. A UTF-8 BOM at the start is removed.
4. Print each answer with its run time. If `-o` is given, write the same text to that file.

The only difference is **how the day's code is found**:

- **Python** loads `<day>/solution.py` at run time with `importlib`. Folder names like `01` are not valid Python package names, so it loads by file path. New days are found automatically.
- **Rust** compiles every day into the binary. `aoc.rs` includes each day with `#[path = "01/solution.rs"] mod day01;` and lists it in `solvers()`.
- **Go** compiles every day into the binary too. Each day folder is its own package (`aoc2026/01`, package name `day01`), imported in `aoc.go` and listed in the `solvers` map.

An answer of "not solved" means the part is not solved yet: Python's `None`, Rust's `Ok(None)`, Go's `nil`.

## Adding a new day

1. Create a folder `NN` (e.g. `03`) with `input.txt` and a `README.md`.
2. **Python:** add `solution.py`:

   ```python
   def part1(text: str):
       ...

   def part2(text: str):
       ...  # return None until it is solved
   ```

3. **Rust:** add `solution.rs` with:

   ```rust
   pub fn part1(input: &str) -> Result<Option<u64>, String> { ... }
   pub fn part2(input: &str) -> Result<Option<u64>, String> { Ok(None) }
   ```

   and register it in `aoc.rs`:

   ```rust
   #[path = "03/solution.rs"]
   mod day03;
   // in solvers():
   3 => Some([solver!(day03::part1), solver!(day03::part2)]),
   ```

4. **Go:** add `solution.go` with `package day03` and:

   ```go
   func Part1(input string) (*int, error) { ... }
   func Part2(input string) (*int, error) { return nil, nil } // nil = not solved
   ```

   and register it in `aoc.go`:

   ```go
   import day03 "aoc2026/03"
   // in solvers:
   3: {wrap(day03.Part1), wrap(day03.Part2)},
   ```

The answer type is not fixed. Rust accepts any type that implements `Display`, Go any type, e.g. `Option<String>` / `*string` for text answers.

## Progress

| Day | Title | Part 1 | Part 2 | Python | Rust | Go |
|-----|-------|--------|--------|--------|------|----|
| [01](./01/README.md) | Dusty Shed | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [02](./02/README.md) | Fulminating Farmland | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [03](./03/README.md) | Foggy Forest | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [04](./04/README.md) | Perilous Pier | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [05](./05/README.md) | Rhythmic Factory | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [06](./06/README.md) | Obscured Airfield | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [07](./07/README.md) | Lava Flows | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [08](./08/README.md) | Word Pass | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [09](./09/README.md) | Peaceful Parlor | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [10](./10/README.md) | Icy Expanse | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [11](./11/README.md) | Sprawling Warehouse | ⭐ | ⭐ | ✅ | ✅ | ✅ |
| [12](./12/README.md) | Unfathomable Workshop | ⭐ | ⭐ | ✅ | ✅ | ✅ |
