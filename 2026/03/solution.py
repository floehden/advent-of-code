"""Day 03: Foggy Forest.

Part 1: count the grid-aligned squares that have a tree (#) on all four corners.
Part 2: count such squares at any rotation.
"""

from itertools import combinations


def parse(text: str) -> list[str]:
    rows = [line.strip() for line in text.splitlines() if line.strip()]
    unknown = set("".join(rows)) - {"#", "."}
    if unknown:
        raise ValueError(f"Unknown characters in map: {''.join(sorted(unknown))}")
    return rows


def is_tree(rows: list[str], row: int, col: int) -> bool:
    return row < len(rows) and col < len(rows[row]) and rows[row][col] == "#"


def part1(text: str) -> int:
    rows = parse(text)
    count = 0
    for r, line in enumerate(rows):
        trees = [c for c, cell in enumerate(line) if cell == "#"]
        # Every pair of trees in a row is the top edge of at most one square:
        # the one whose side equals their distance, extending downwards.
        for left, right in combinations(trees, 2):
            side = right - left
            if is_tree(rows, r + side, left) and is_tree(rows, r + side, right):
                count += 1
    return count


def part2(text: str) -> int:
    rows = parse(text)
    trees = [(r, c) for r, line in enumerate(rows) for c, cell in enumerate(line) if cell == "#"]
    tree_set = set(trees)
    count = 0
    for ar, ac in trees:
        for br, bc in trees:
            dr, dc = br - ar, bc - ac
            # Walking around a square, its four edges are one vector rotated by
            # 90° each time. Exactly one of them points right and not up
            # (dc > 0, dr >= 0), so only that edge is used: every square once.
            if dc <= 0 or dr < 0:
                continue
            # Rotate (dr, dc) by 90°: (dc, -dr). The other two corners are
            # b and a moved by that rotated vector.
            if (br + dc, bc - dr) in tree_set and (ar + dc, ac - dr) in tree_set:
                count += 1
    return count
