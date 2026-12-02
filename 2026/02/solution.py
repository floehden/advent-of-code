"""Day 02: Fulminating Farmland.

Part 1: total distance a robot travels along the repeating waypoint
pattern "roygbv", always moving to the next waypoint of the given color.
Part 2: rearrange the program greedily so every move is as long as possible.
"""

COLORS = "roygbv"


def parse(text: str) -> str:
    program = "".join(text.split()).lower()
    unknown = set(program) - set(COLORS)
    if unknown:
        raise ValueError(f"Unknown colors in program: {''.join(sorted(unknown))}")
    return program


def step(position: int, color: str) -> int:
    """Distance from `position` (index in COLORS) to the next waypoint of `color`.

    Always between 1 and 6: the current waypoint itself does not count,
    so going to the same color travels a full cycle of 6.
    """
    return (COLORS.index(color) - position - 1) % len(COLORS) + 1


def part1(text: str) -> int:
    position = 0  # starts on red
    total = 0
    for color in parse(text):
        total += step(position, color)
        position = COLORS.index(color)
    return total


def part2(text: str) -> int:
    """Greedy rearrangement: always take the remaining color that moves furthest.

    From color index p, distance 6 is color p itself, 5 is p-1, 4 is p-2, ...
    so the preference order is p, p-1, p-2, ... (mod 6).
    """
    remaining = {color: 0 for color in COLORS}
    for color in parse(text):
        remaining[color] += 1

    position = 0  # starts on red
    total = 0
    for _ in range(sum(remaining.values())):
        for back in range(len(COLORS)):  # back=0 -> distance 6, back=1 -> 5, ...
            color = COLORS[(position - back) % len(COLORS)]
            if remaining[color]:
                break
        remaining[color] -= 1
        total += step(position, color)
        position = COLORS.index(color)
    return total
