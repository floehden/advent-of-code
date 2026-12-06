"""Day 06: Obscured Airfield.

The lights form a square grid, described only by their wire connections.
Part 1: the ID of the light in the middle of the grid.
Part 2: rotate/flip the grid so lights 1, 2 and 3 land on given coordinates;
where does light 2026 end up?
"""

import math
from collections import defaultdict, deque

Graph = dict[int, set[int]]
Point = tuple[int, int]

# Part 2: where lights 1, 2 and 3 must go, and the light to find.
ANCHORS: dict[int, Point] = {1: (47, 30), 2: (29, 59), 3: (56, 35)}
TARGET = 2026

# The 8 rotations and reflections of a square, as (a, b, c, d) for
# (x, y) -> (a*x + b*y, c*x + d*y).
SYMMETRIES = [
    (1, 0, 0, 1), (0, -1, 1, 0), (-1, 0, 0, -1), (0, 1, -1, 0),   # rotations
    (1, 0, 0, -1), (-1, 0, 0, 1), (0, 1, 1, 0), (0, -1, -1, 0),   # reflections
]


def parse(text: str) -> Graph:
    """Undirected graph: light ID -> IDs of the lights it is wired to."""
    graph: Graph = defaultdict(set)
    for line in text.splitlines():
        line = line.strip()
        if not line:
            continue
        light, sep, others = line.partition("-")
        if not sep:
            raise ValueError(f"Missing '-' in line: {line!r}")
        try:
            a = int(light)
            graph[a]  # a light may have no connections listed on its own line
            for other in filter(None, (o.strip() for o in others.split(","))):
                b = int(other)
                graph[a].add(b)
                graph[b].add(a)
        except ValueError:
            raise ValueError(f"Not a light ID in line: {line!r}") from None
    if not graph:
        raise ValueError("No lights found in input")
    return dict(graph)


def distances(graph: Graph, start: int) -> dict[int, int]:
    """Breadth-first search: fewest wires from `start` to every light."""
    dist = {start: 0}
    queue = deque([start])
    while queue:
        light = queue.popleft()
        for neighbor in graph[light]:
            if neighbor not in dist:
                dist[neighbor] = dist[light] + 1
                queue.append(neighbor)
    return dist


def layout(graph: Graph) -> tuple[int, dict[int, Point]]:
    """Grid side length and an (x, y) position for every light.

    Corner A goes at (0, 0) and a corner B on the same edge at (n-1, 0). In a
    grid, the wire distance is the x difference plus the y difference, so
    dist_A = x + y and dist_B = (n-1-x) + y, which gives x and y. The result
    is the real grid up to rotation and reflection.
    """
    side = math.isqrt(len(graph))
    if side * side != len(graph):
        raise ValueError(f"{len(graph)} lights don't form a square grid")
    if side == 1:
        return 1, {next(iter(graph)): (0, 0)}

    corners = sorted(light for light, wires in graph.items() if len(wires) == 2)
    if len(corners) != 4:
        raise ValueError(f"Expected 4 corner lights (2 wires each), found {len(corners)}")
    a = corners[0]
    from_a = distances(graph, a)
    # The corners on the same edge as A are n-1 away, the opposite one 2(n-1).
    b = next((c for c in corners if from_a.get(c) == side - 1), None)
    if b is None:
        raise ValueError("No corner on the same edge as the first corner")
    from_b = distances(graph, b)

    positions: dict[int, Point] = {}
    for light in graph:
        if light not in from_a:
            raise ValueError(f"Light {light} is not connected to the grid")
        twice_x = from_a[light] - from_b[light] + side - 1
        x, y = twice_x // 2, from_a[light] - twice_x // 2
        if twice_x % 2 or not (0 <= x < side and 0 <= y < side):
            raise ValueError(f"Light {light} doesn't fit in the grid")
        positions[light] = (x, y)

    # Check that it really is a grid: one light per position, wires between neighbors.
    if len(set(positions.values())) != len(positions):
        raise ValueError("Two lights got the same grid position")
    for light, wires in graph.items():
        (x1, y1) = positions[light]
        for other in wires:
            (x2, y2) = positions[other]
            if abs(x1 - x2) + abs(y1 - y2) != 1:
                raise ValueError(f"Wire {light}-{other} doesn't join neighboring lights")
    return side, positions


def middle(graph: Graph) -> int:
    side, positions = layout(graph)
    if side % 2 == 0:
        raise ValueError(f"A {side}x{side} grid has no single middle light")
    center = ((side - 1) // 2, (side - 1) // 2)
    return next(light for light, p in positions.items() if p == center)


def place(graph: Graph, anchors: dict[int, Point], light: int) -> Point:
    """Where `light` ends up once the grid is placed so `anchors` match.

    Tries every rotation/reflection M of the grid, moved so the first anchor
    lands on its coordinates: position = anchor_1 + M * (grid_light - grid_1).
    Connected lights stay 1 apart. The orientations that put all anchors in
    place must agree on where `light` goes.
    """
    _, grid = layout(graph)
    missing = [lamp for lamp in [*anchors, light] if lamp not in grid]
    if missing:
        raise ValueError(f"Lights not in the grid: {missing}")
    first, (fx, fy) = next(iter(anchors.items()))
    gx, gy = grid[first]

    def transform(m, lamp: int) -> Point:
        a, b, c, d = m
        dx, dy = grid[lamp][0] - gx, grid[lamp][1] - gy
        return fx + a * dx + b * dy, fy + c * dx + d * dy

    results = {
        transform(m, light)
        for m in SYMMETRIES
        if all(transform(m, lamp) == p for lamp, p in anchors.items())
    }
    if len(results) != 1:
        raise ValueError(f"Expected one placement of light {light}, found {len(results)}")
    return results.pop()


def part1(text: str) -> int:
    return middle(parse(text))


def part2(text: str) -> str:
    x, y = place(parse(text), ANCHORS, TARGET)
    return f"{x},{y}"
