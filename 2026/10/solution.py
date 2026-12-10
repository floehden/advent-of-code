"""Day 10: Icy Expanse.

Robots are interchangeable, so a region's answer is the cheapest assignment of
robots to distinct shelters, where the cost of a pair is the BFS distance in the
maze. Blocking never costs extra: when a robot's path is blocked by another
robot, the two can swap destinations, which keeps the total the same.

The assignment is a DP over subsets of shelters: robot i (in a fixed order)
picks a shelter not yet in the subset.

Part 2 (broadcast): every robot lives in its own walled compartment, so robots
never meet; each one is a small automaton (tile = state, move = input) and we
need the shortest move sequence that leaves all of them in a shelter. That's an
A* search over the joint positions. Its heuristic is the exact answer for the
hardest *pair* of robots, precomputed by a backward BFS for every pair.
"""

import heapq
from collections import deque
from math import prod

INF = float("inf")


def parse(text: str) -> list[list[str]]:
    blocks = text.replace("\r", "").strip().split("\n\n")
    regions = []
    for block in blocks:
        grid = [line.strip() for line in block.splitlines() if line.strip()]
        bad = set("".join(grid)) - set("#.@S")
        if bad:
            raise ValueError(f"Unknown tiles: {''.join(sorted(bad))}")
        regions.append(grid)
    return regions


def distances(grid: list[str], start: tuple[int, int]) -> dict[tuple[int, int], int]:
    """BFS distances from start to every reachable non-crystal tile."""
    dist = {start: 0}
    queue = deque([start])
    while queue:
        r, c = queue.popleft()
        for nr, nc in ((r - 1, c), (r + 1, c), (r, c - 1), (r, c + 1)):
            if (
                0 <= nr < len(grid)
                and 0 <= nc < len(grid[nr])
                and grid[nr][nc] != "#"
                and (nr, nc) not in dist
            ):
                dist[nr, nc] = dist[r, c] + 1
                queue.append((nr, nc))
    return dist


def min_instructions(grid: list[str]) -> int:
    tiles = [(r, c) for r, row in enumerate(grid) for c, ch in enumerate(row)]
    robots = [p for p in tiles if grid[p[0]][p[1]] == "@"]
    shelters = [p for p in tiles if grid[p[0]][p[1]] == "S"]
    if len(robots) > len(shelters):
        raise ValueError(f"{len(robots)} robots but only {len(shelters)} shelters")

    # cost[i][j]: instructions for robot i to reach shelter j
    from_shelter = [distances(grid, s) for s in shelters]
    cost = [[d.get(robot, INF) for d in from_shelter] for robot in robots]

    # best[mask]: cheapest way to place the first popcount(mask) robots on the shelters in mask
    best = [INF] * (1 << len(shelters))
    best[0] = 0
    for mask in range(1 << len(shelters)):
        i = mask.bit_count()
        if best[mask] == INF or i == len(robots):
            continue
        for j in range(len(shelters)):
            if not mask >> j & 1:
                new = mask | 1 << j
                best[new] = min(best[new], best[mask] + cost[i][j])

    result = min(best[m] for m in range(1 << len(shelters)) if m.bit_count() == len(robots))
    if result == INF:
        raise ValueError("Not every robot can reach its own shelter")
    return result


def part1(text: str) -> int:
    return prod(min_instructions(grid) for grid in parse(text))


# ---------------------------------------------------------------- part 2

MOVES = ((-1, 0), (1, 0), (0, -1), (0, 1))  # up, down, left, right


class Robot:
    """One robot's compartment as a small automaton: tiles are states, moves are inputs."""

    def __init__(self, grid: list[str], start: tuple[int, int]):
        tiles = list(distances(grid, start))  # everything this robot can ever reach
        index = {tile: i for i, tile in enumerate(tiles)}
        self.start = index[start]
        # step[x][d]: tile after broadcasting move d (a blocked robot stays put)
        self.step = [tuple(index.get((r + dr, c + dc), index[r, c]) for dr, dc in MOVES) for r, c in tiles]
        self.shelter = [grid[r][c] == "S" for r, c in tiles]
        # back[d][x]: tiles that move d takes to x
        self.back = [[[] for _ in tiles] for _ in MOVES]
        for x, row in enumerate(self.step):
            for d, y in enumerate(row):
                self.back[d][y].append(x)
        self.tiles = tiles


def pair_distances(a: Robot, b: Robot) -> list[int]:
    """dist[x * len(b) + y]: fewest broadcasts to put both robots in shelters, from
    a on tile x and b on tile y (-1 if impossible). Backward BFS from all goal pairs."""
    m = len(b.tiles)
    dist = [-1] * (len(a.tiles) * m)
    queue = deque()
    for x in range(len(a.tiles)):
        for y in range(m):
            if a.shelter[x] and b.shelter[y]:
                dist[x * m + y] = 0
                queue.append((x, y))
    while queue:
        x, y = queue.popleft()
        for d in range(4):
            for px in a.back[d][x]:
                for py in b.back[d][y]:
                    if dist[px * m + py] < 0:
                        dist[px * m + py] = dist[x * m + y] + 1
                        queue.append((px, py))
    return dist


def broadcast_instructions(grid: list[str]) -> int:
    starts = [(r, c) for r, row in enumerate(grid) for c, ch in enumerate(row) if ch == "@"]
    robots = [Robot(grid, start) for start in starts]
    for robot in robots:
        if sum(grid[r][c] == "@" for r, c in robot.tiles) > 1:
            raise ValueError("Robots sharing a compartment are not supported")

    # Heuristic: the hardest pair of robots alone already needs this many broadcasts.
    pairs = [
        (i, j, len(robots[j].tiles), pair_distances(robots[i], robots[j]))
        for i in range(len(robots))
        for j in range(i + 1, len(robots))
    ]

    def estimate(state):
        best = 0
        for i, j, m, dist in pairs:
            d = dist[state[i] * m + state[j]]
            if d < 0:
                return None  # this pair can never finish together
            best = max(best, d)
        return best

    start = tuple(robot.start for robot in robots)
    h = estimate(start)
    if h is None:
        raise ValueError("The robots can never all be in shelters at once")
    # A*; ties go to the deeper state. The heuristic is consistent, so the first
    # goal popped is optimal.
    best_g = {start: 0}
    heap = [(h, 0, start)]
    while heap:
        _, neg_g, state = heapq.heappop(heap)
        g = -neg_g
        if best_g[state] < g:
            continue
        if all(robot.shelter[x] for robot, x in zip(robots, state)):
            return g
        for d in range(4):
            nxt = tuple(robot.step[x][d] for robot, x in zip(robots, state))
            if g + 1 < best_g.get(nxt, INF):
                h = estimate(nxt)
                if h is not None:
                    best_g[nxt] = g + 1
                    heapq.heappush(heap, (g + 1 + h, -(g + 1), nxt))
    raise ValueError("The robots can never all be in shelters at once")


def part2(text: str) -> int:
    return prod(broadcast_instructions(grid) for grid in parse(text))
