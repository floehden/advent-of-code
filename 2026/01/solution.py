"""Day 01: Dusty Shed.

Part 1: multiply together the three IDs that appear most often.
Part 2: multiply together the three IDs that appear least often.
"""

from collections import Counter
from math import prod


def parse(text: str) -> list[int]:
    return [int(token) for token in text.split()]


def product_of_extremes(text: str, *, most_common: bool, n: int = 3) -> int:
    """Multiply the n most (or least) frequent IDs.

    Raises if the selection is ambiguous, i.e. the n-th and (n+1)-th IDs
    in the frequency ranking appear equally often.
    """
    counts = Counter(parse(text))
    ranking = sorted(counts.items(), key=lambda item: item[1], reverse=most_common)
    if len(ranking) < n:
        raise ValueError(f"Input contains fewer than {n} distinct IDs.")
    if len(ranking) > n and ranking[n - 1][1] == ranking[n][1]:
        (a, count), (b, _) = ranking[n - 1], ranking[n]
        raise ValueError(f"Ambiguous: IDs {a} and {b} tie at position {n} ({count} occurrences).")
    return prod(id_ for id_, _ in ranking[:n])


def part1(text: str) -> int:
    return product_of_extremes(text, most_common=True)


def part2(text: str) -> int:
    return product_of_extremes(text, most_common=False)
