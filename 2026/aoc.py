"""Advent of Code 2026 runner.

Each day lives in its own folder (01, 02, ...) containing a ``solution.py``
that defines ``part1(text)`` and optionally ``part2(text)``. Both receive the
raw puzzle input as a string and return the answer (or ``None`` if not solved).

Usage (from the 2026 folder):
    python aoc.py 1
    python aoc.py 1 -i 01/input.txt -o results/day01.txt
    python aoc.py 1 --part 1
"""

import argparse
import importlib.util
import sys
import time
from pathlib import Path
from types import ModuleType

ROOT = Path(__file__).resolve().parent


def load_day(day: int) -> ModuleType:
    path = ROOT / f"{day:02d}" / "solution.py"
    if not path.is_file():
        raise SystemExit(f"No solution found for day {day}: {path}")
    spec = importlib.util.spec_from_file_location(f"day{day:02d}", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Run an Advent of Code 2026 solution.")
    parser.add_argument("day", type=int, help="day number (1-25)")
    parser.add_argument(
        "-i", "--input", type=Path,
        help="path to the puzzle input (default: <day>/input.txt)",
    )
    parser.add_argument(
        "-o", "--output", type=Path,
        help="file to write the results to (default: print only)",
    )
    parser.add_argument(
        "-p", "--part", type=int, choices=(1, 2),
        help="run only this part (default: both)",
    )
    args = parser.parse_args(argv)

    module = load_day(args.day)
    input_path = args.input or ROOT / f"{args.day:02d}" / "input.txt"
    if not input_path.is_file():
        raise SystemExit(f"Input file not found: {input_path}")
    text = input_path.read_text(encoding="utf-8-sig")

    parts = [args.part] if args.part else [1, 2]
    lines = [f"Day {args.day:02d}"]
    for part in parts:
        func = getattr(module, f"part{part}", None)
        if func is None:
            continue
        start = time.perf_counter()
        result = func(text)
        elapsed = (time.perf_counter() - start) * 1000
        shown = "not solved" if result is None else result
        lines.append(f"Part {part}: {shown}  ({elapsed:.2f} ms)")

    output = "\n".join(lines)
    print(output)
    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(output + "\n", encoding="utf-8")
        print(f"Results written to {args.output.resolve()}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
