# Advent of Code

My solutions to [Advent of Code](https://adventofcode.com/). I use it to practise problem solving and to learn new programming languages.

## What is Advent of Code?

Advent of Code is an Advent calendar of programming puzzles by Eric Wastl, running every December since 2015. Each day unlocks a new puzzle with a short Christmas story. Every puzzle has two parts:

- **Part 1** poses a problem about your personal puzzle input.
- **Part 2** unlocks after you solve part 1. It usually twists the problem, often so that the simple approach from part 1 is no longer fast enough.

Each solved part earns a star. Every participant gets their own input, so the answer is a single number or string that you submit on the website. Any programming language works, or none at all.

## Why this repository

Advent of Code is a good way to learn a new language. The puzzles are small and self-contained, and they cover the everyday basics: reading files, parsing text, collections, sorting, recursion and algorithms. Solving the same puzzle in several languages shows how each one handles the same problem.

- **2022 and 2023:** Python, one standalone script per puzzle.
- **2026:** every day is solved in **Python**, **Rust** and **Go**, with the same algorithm and a shared command-line interface. That makes the languages easy to compare side by side.

## Repository structure

```text
advent-of-code/
├── 2022/                 # Python scripts, days 01–08
│   └── 01/
│       ├── script.py     # part 1
│       └── scriptp2.py   # part 2 (script2.py on later days)
├── 2023/                 # Python scripts, days 01, 02, 04, 05
│   └── 01/
│       ├── exercise1.py  # part 1
│       └── exercise2.py  # part 2
├── 2026/                 # Python, Rust and Go, one runner per language
│   ├── aoc.py  aoc.rs  aoc.go
│   ├── Cargo.toml  go.mod
│   └── 01/
│       ├── README.md     # task, explanation of the solution, answers
│       ├── solution.py
│       ├── solution.rs
│       └── solution.go
└── .gitignore
```

The 2026 folder has its own [README](2026/README.md) with setup, usage, how the runners work and how to add a new day. Each day's README explains how its solution works.

## Getting started

### 2026 (Python, Rust, Go)

The 2026 solutions are developed and run in **WSL (Ubuntu)**, with Python 3.15, Rust 1.100 and Go 1.27. From the `2026` folder:

```bash
python aoc.py 1                  # Python
cargo run -r -- 1                # Rust
go run . 1                       # Go

python aoc.py 2 -i 02/input.txt -o results/day02.txt -p 2
```

All three runners take the same arguments: the day number, `-i` for the input file, `-o` for an output file and `-p` to run only one part. See the [2026 README](2026/README.md) for details and installation.

### 2022 and 2023 (Python)

Each script reads `input.txt` and writes its answer to `output.txt` in the current folder. Run it from inside the day's folder:

```bash
cd 2023/01
python exercise1.py
```

## Puzzle inputs

Puzzle inputs are **not** in this repository. The Advent of Code creator asks people not to publish their inputs, so `.gitignore` excludes all `input*.txt` files.

To run a solution, log in at [adventofcode.com](https://adventofcode.com/), open the day's puzzle and save your input as `input.txt` in that day's folder.

## Progress

| Year | Days | Languages |
|------|------|-----------|
| 2022 | 01–08 | Python |
| 2023 | 01, 02, 04, 05 | Python |
| 2026 | 01–07, both parts | Python, Rust, Go |

## Author

Florian Löhden

Advent of Code is created by [Eric Wastl](https://was.tl/). All puzzles and stories belong to Advent of Code; this repository only contains my solutions.
