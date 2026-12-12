"""Day 11: Sprawling Warehouse.

A program for a one-register machine: each line is `acc = acc + X` or
`acc = X - acc`, optionally followed by `if acc < Y` / `if acc > Y`.
Part 1: run it top to bottom with the accumulator starting at item 2026.
Part 2: the program really maps locations to items; count every integer
starting value that ends at 2026.
"""

import re

ITEM = 2026

LINE = re.compile(r"acc = (?:acc \+ (-?\d+)|(-?\d+) - acc)(?: if acc ([<>]) (-?\d+))?")

# An instruction is (op, x, cond, y): op is "add" (acc + x) or "sub" (x - acc);
# cond is "<", ">" or None (always run), and y is the condition's bound.
Instruction = tuple[str, int, str | None, int]


def parse(text: str) -> list[Instruction]:
    program = []
    for line in text.splitlines():
        line = line.strip()
        if not line:
            continue
        m = LINE.fullmatch(line)
        if not m:
            raise ValueError(f"Unknown instruction: {line!r}")
        add, sub, cond, bound = m.groups()
        op, x = ("add", int(add)) if add is not None else ("sub", int(sub))
        program.append((op, x, cond, int(bound) if bound is not None else 0))
    if not program:
        raise ValueError("No instructions found in input")
    return program


def run(program: list[Instruction], acc: int) -> int:
    """The accumulator after running every instruction once, top to bottom."""
    for op, x, cond, y in program:
        if cond == "<" and not acc < y or cond == ">" and not acc > y:
            continue
        acc = acc + x if op == "add" else x - acc
    return acc


# Part 2 counts over all integers. "Infinity" is 2^62 so the same code works
# with 64-bit integers in Rust and Go; LIMIT keeps every real breakpoint far
# away from it (each instruction moves the infinite ends by at most |X|).
INF = 1 << 62
LIMIT = 1 << 60

# A step function over the integers: sorted, disjoint pieces (lo, hi, count),
# meaning every value from lo to hi (inclusive) has that count. Values not in
# any piece have count 0.
Pieces = list[tuple[int, int, int]]


def add_pieces(pieces: Pieces) -> Pieces:
    """Sum overlapping pieces into sorted, disjoint pieces."""
    bounds = sorted({lo for lo, _, _ in pieces} | {hi + 1 for _, hi, _ in pieces})
    result: Pieces = []
    for start, end in zip(bounds, bounds[1:]):
        count = sum(n for lo, hi, n in pieces if lo <= start and end - 1 <= hi)
        if not count:
            continue
        if result and result[-1][1] == start - 1 and result[-1][2] == count:
            result[-1] = (result[-1][0], end - 1, count)  # merge equal neighbors
        else:
            result.append((start, end - 1, count))
    return result


def step(pieces: Pieces, instruction: Instruction) -> Pieces:
    """Counts after one instruction, from the counts before it.

    Values where the condition fails keep their count. Values where it holds
    move: `acc + x` shifts a piece, `x - acc` mirrors it. Moved and kept
    pieces can overlap; their counts add up.
    """
    op, x, cond, y = instruction
    result: Pieces = []
    for lo, hi, n in pieces:
        if cond == "<":  # applies to lo..y-1, keeps y..hi
            applied, kept = (lo, min(hi, y - 1)), (max(lo, y), hi)
        elif cond == ">":  # applies to y+1..hi, keeps lo..y
            applied, kept = (max(lo, y + 1), hi), (lo, min(hi, y))
        else:
            applied, kept = (lo, hi), (1, 0)  # empty
        if kept[0] <= kept[1]:
            result.append((*kept, n))
        a, b = applied
        if a <= b:
            result.append((a + x, b + x, n) if op == "add" else (x - b, x - a, n))
    return add_pieces(result)


def count_inputs(program: list[Instruction], output: int) -> int:
    """How many starting values (any integer) make the program return `output`."""
    if sum(abs(x) + abs(y) for _, x, _, y in program) > LIMIT:
        raise ValueError("Numbers in the program are too large for part 2")
    pieces: Pieces = [(-INF, INF, 1)]  # before the first instruction: each value once
    for instruction in program:
        pieces = step(pieces, instruction)
    return sum(n for lo, hi, n in pieces if lo <= output <= hi)


def part1(text: str) -> int:
    return run(parse(text), ITEM)


def part2(text: str) -> int:
    # The program really maps location IDs to item numbers: count the
    # locations that give item 2026.
    return count_inputs(parse(text), ITEM)
