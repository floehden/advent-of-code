"""Day 08: Word Pass.

Step N appends the N letters starting at the N-th letter, reversed. Instead of
building the string, every password letter is traced back to the letter it was
copied from, until it lands in the seed. That works for part 2's start value
of about 10^14 just as well as for part 1.
"""

import re
from math import isqrt

PART2_OFFSET = 100_000_000_000_000


def parse(text: str) -> tuple[str, int, int]:
    seed = re.search(r"Seed:\s*([a-z]+)", text)
    start = re.search(r"Password start:\s*(\d+)", text)
    length = re.search(r"Password length:\s*(\d+)", text)
    if not (seed and start and length):
        raise ValueError("Expected 'Seed:', 'Password start:' and 'Password length:' lines")
    return seed[1], int(start[1]), int(length[1])


def extend(seed: str, min_length: int) -> list[str]:
    """Run the extension steps literally (used to cross-check letter_at)."""
    letters = list(seed)
    step = 0
    while len(letters) < min_length:
        step += 1
        if 2 * step - 1 > len(letters):
            raise ValueError(f"Seed too short: step {step} needs {2 * step - 1} letters")
        letters.extend(reversed(letters[step - 1 : 2 * step - 1]))
    return letters


def step_of(seed_len: int, pos: int) -> tuple[int, int]:
    """For a 0-based position past the seed: (step that wrote it, offset within that step).

    Before step N the string has seed_len + (N-1)N/2 letters.
    """
    x = pos - seed_len
    m = (isqrt(8 * x + 1) - 1) // 2  # largest m with m(m+1)/2 <= x
    return m + 1, x - m * (m + 1) // 2


def check_seed(seed_len: int, last_pos: int) -> None:
    """Every step up to the one writing last_pos must find enough letters.

    Step s needs 2s-1 letters and has seed_len + s(s-1)/2. The margin grows from
    step 3 on, so checking steps 1..3 is enough.
    """
    if last_pos < seed_len:
        return
    last_step, _ = step_of(seed_len, last_pos)
    for s in range(1, min(last_step, 3) + 1):
        if 2 * s - 1 > seed_len + s * (s - 1) // 2:
            raise ValueError(f"Seed too short: step {s} needs {2 * s - 1} letters")


def letter_at(seed: str, pos: int) -> str:
    """Letter at 0-based position pos of the (conceptually) extended string."""
    while pos >= len(seed):
        step, k = step_of(len(seed), pos)
        pos = 2 * step - 2 - k  # step copies indices step-1 .. 2*step-2 reversed
    return seed[pos]


def password(seed: str, start: int, length: int) -> str:
    if start < 1 or length < 1:
        raise ValueError("Password start and length must be at least 1")
    check_seed(len(seed), start + length - 2)
    return "".join(letter_at(seed, start - 1 + i) for i in range(length))


def part1(text: str) -> str:
    return password(*parse(text))


def part2(text: str) -> str:
    seed, start, length = parse(text)
    return password(seed, start + PART2_OFFSET, length)
