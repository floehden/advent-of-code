"""Day 04: Perilous Pier.

Part 1: for each barcode, the fewest printer instructions (shortest repeating
pattern) that reproduce all readable colors; '?' may be any color.
Part 2: the same for all lines joined into one long barcode.
"""

COLORS = set("roygbv")


def parse(text: str) -> list[str]:
    barcodes = [line.strip().lower() for line in text.splitlines() if line.strip()]
    unknown = set("".join(barcodes)) - COLORS - {"?"}
    if unknown:
        raise ValueError(f"Unknown characters in barcodes: {''.join(sorted(unknown))}")
    return barcodes


def fits(barcode: str, period: int) -> bool:
    """True if repeating a pattern of length `period` can produce `barcode`.

    Position i is printed by instruction i % period, so all readable colors
    at positions with the same remainder must be equal.
    """
    pattern: list[str | None] = [None] * period
    for i, color in enumerate(barcode):
        if color == "?":
            continue
        slot = i % period
        if pattern[slot] is None:
            pattern[slot] = color
        elif pattern[slot] != color:
            return False
    return True


def min_instructions(barcode: str) -> int:
    # period == len(barcode) always fits, so this always returns.
    return next(p for p in range(1, len(barcode) + 1) if fits(barcode, p))


def part1(text: str) -> int:
    return sum(min_instructions(barcode) for barcode in parse(text))


def part2(text: str) -> int:
    # The whole input is one barcode: join the lines and solve it like part 1.
    return min_instructions("".join(parse(text)))
