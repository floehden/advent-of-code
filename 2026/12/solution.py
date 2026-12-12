"""Day 12: Unfathomable Workshop.

Each room type has a template (a square grid of room names) and a maze (walls
and floor, with one door in the middle of each side). The workshop is room T's
template, expanded 8 times (every name replaced by that room's template), then
every name replaced by its maze.
Part 1: the fewest steps from any open cell in the leftmost column to any open
cell in the rightmost column.

The map is far too large to build (19^10 cells per side). Instead, every block
(a room type expanded k times) is summed up by the distances between the four
doors in the middle of its sides. That is exact here because the doors away
from the middle of a block's side never lead to another door on its edge; the
code checks this at every level.
Part 2: there is no puzzle; the last star comes free with the other 23.
"""

import heapq
import math
import re

TOP = "T"
EXPANSIONS = 8
INF = math.inf

DOORS = "NESW"
# Leaving through door p: step (di, dj) into the neighbor, arriving at its door q.
STEP = {"N": (-1, 0, "S"), "E": (0, 1, "W"), "S": (1, 0, "N"), "W": (0, -1, "E")}

Rooms = dict[str, tuple[list[str], list[str]]]  # name -> (template, maze)
Distances = dict[tuple[str, str], float]  # (door, door) -> steps


def parse(text: str) -> tuple[int, Rooms]:
    rooms: Rooms = {}
    for name, body in re.findall(r'Room "(.)":\s*\n(.*?)(?=\nRoom "|\Z)', text, re.S):
        lines = body.split()
        size = len(lines[0]) if lines else 0
        if len(lines) != 2 * size or any(len(line) != size for line in lines):
            raise ValueError(f"Room {name!r}: expected a {size}x{size} template and maze")
        rooms[name] = (lines[:size], lines[size:])
    if TOP not in rooms:
        raise ValueError(f"No room {TOP!r} in input")
    n = len(rooms[TOP][0])
    for name, (template, maze) in rooms.items():
        if len(template) != n or n % 2 == 0:
            raise ValueError(f"Room {name!r}: all rooms must be the same odd size")
        if unknown := set("".join(template)) - rooms.keys():
            raise ValueError(f"Room {name!r} uses unknown rooms: {''.join(sorted(unknown))}")
        if set("".join(maze)) - set("#."):
            raise ValueError(f"Room {name!r}: maze may only contain '#' and '.'")
        edge = {(r, c) for r in range(n) for c in range(n)
                if (r in (0, n - 1) or c in (0, n - 1)) and maze[r][c] == "."}
        if edge != set(door_cells(n).values()):
            raise ValueError(f"Room {name!r}: the edge must be wall except one door per side")
    return n, rooms


def door_cells(n: int) -> dict[str, tuple[int, int]]:
    m = n // 2
    return {"N": (0, m), "E": (m, n - 1), "S": (n - 1, m), "W": (m, 0)}


def room_distances(maze: list[str]) -> Distances:
    """Steps between the room's four doors inside its maze (BFS)."""
    n = len(maze)
    cells = door_cells(n)
    result: Distances = {}
    for p, start in cells.items():
        dist = {start: 0}
        queue = [start]
        for r, c in queue:
            for a, b in ((r + 1, c), (r - 1, c), (r, c + 1), (r, c - 1)):
                if 0 <= a < n and 0 <= b < n and maze[a][b] == "." and (a, b) not in dist:
                    dist[a, b] = dist[r, c] + 1
                    queue.append((a, b))
        for q, cell in cells.items():
            result[p, q] = dist.get(cell, INF)
    return result


def neighbors(n, template, dist, node):
    """Edges of a block's door graph: (sub-block row, column, door) nodes."""
    i, j, p = node
    inside = dist[template[i][j]]
    for q in DOORS:
        if q != p and inside[p, q] < INF:
            yield inside[p, q], (i, j, q)
    di, dj, q = STEP[p]
    if 0 <= i + di < n and 0 <= j + dj < n:
        yield 1, (i + di, j + dj, q)


def shortest(n, template, dist, sources) -> dict:
    """Dijkstra over a block's door graph from several start doors."""
    best: dict = {}
    queue = [(0, node) for node in sources]
    while queue:
        d, node = heapq.heappop(queue)
        if node in best:
            continue
        best[node] = d
        for w, nxt in neighbors(n, template, dist, node):
            if nxt not in best:
                heapq.heappush(queue, (d + w, nxt))
    return best


def middle(n: int, door: str) -> tuple[int, int, str]:
    """The sub-block whose door is in the middle of the block's side."""
    m = n // 2
    return {"N": (0, m, "N"), "E": (m, n - 1, "E"), "S": (n - 1, m, "S"), "W": (m, 0, "W")}[door]


def edge_doors(n: int):
    """Every sub-block door on the outside of the block."""
    for k in range(n):
        yield from ((0, k, "N"), (k, n - 1, "E"), (n - 1, k, "S"), (k, 0, "W"))


def check_middle_doors(n, template, dist, name, level):
    """Fail unless only the middle doors of the block's sides are useful.

    A door on the block's edge is useful if it connects, inside the block, to
    another door on the edge. If at every level only middle doors are useful,
    paths only ever cross between blocks at middle doors, and the middle-door
    distances are exact.
    """
    component: dict = {}
    for start in edge_doors(n):
        if start in component:
            continue
        group = shortest(n, template, dist, [start])  # everything reachable
        for node in group:
            component[node] = start
    sizes: dict = {}
    for door in edge_doors(n):
        sizes[component[door]] = sizes.get(component[door], 0) + 1
    for door in edge_doors(n):
        if door != middle(n, door[2]) and sizes[component[door]] > 1:
            raise ValueError(
                f"Room {name!r} at level {level}: door {door} away from the middle "
                "connects to another edge door; the middle-door shortcut isn't exact"
            )


def fewest_steps(n: int, rooms: Rooms, expansions: int, top: str = TOP) -> int:
    # Level 0: every room is one maze.
    dist = {name: room_distances(maze) for name, (_, maze) in rooms.items()}
    # Level k: a block is its template filled with level k-1 blocks.
    for level in range(1, expansions + 1):
        next_dist = {}
        for name, (template, _) in rooms.items():
            check_middle_doors(n, template, dist, name, level)
            next_dist[name] = {}
            for p in DOORS:
                best = shortest(n, template, dist, [middle(n, p)])
                for q in DOORS:
                    next_dist[name][p, q] = best.get(middle(n, q), INF)
        dist = next_dist
    # The workshop: the top template filled with fully expanded blocks. Start at
    # the left door of any left-column block, end at any right-column block.
    template = rooms[top][0]
    best = shortest(n, template, dist, [(i, 0, "W") for i in range(n)])
    steps = min(best.get((i, n - 1, "E"), INF) for i in range(n))
    if steps == INF:
        raise ValueError("No path from the leftmost to the rightmost column")
    return steps


def part1(text: str) -> int:
    n, rooms = parse(text)
    return fewest_steps(n, rooms, EXPANSIONS)


def part2(text: str) -> str:
    return "no puzzle: the last star is free"
