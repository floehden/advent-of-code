"""Day 09: Peaceful Parlor.

Every non-obstruction tile is a trace with exactly two connections. Each side
shared by two neighbouring traces is a connection that is unknown, yes or no
(sides at the border or next to an obstruction are always no). Known traces fix
their sides, and then these rules are applied until nothing changes:

* a trace with two "yes" sides has "no" on the other sides;
* a trace whose "yes" plus unknown sides are exactly two has "yes" on all of them;
* part 2 only: a side must not close a loop unless that loop holds every trace.

Part 1 counts the tiles whose four sides end up known. Part 2 needs every side
known, forming one closed loop.
"""

# Directions: up, right, down, left.
DR = (-1, 0, 1, 0)
DC = (0, 1, 0, -1)

SHAPES = {  # shape -> connected directions
    "|": (0, 2),
    "-": (1, 3),
    "F": (1, 2),
    "7": (2, 3),
    "L": (0, 1),
    "J": (0, 3),
}
SHAPE_OF = {dirs: shape for shape, dirs in SHAPES.items()}
BASE_TIME = {"|": 2, "-": 3, "F": 5, "7": 7, "L": 11, "J": 13}

UNKNOWN, YES, NO = 0, 1, 2


def parse(text: str) -> list[str]:
    grid = [line.strip() for line in text.splitlines() if line.strip()]
    if not grid or any(len(row) != len(grid[0]) for row in grid):
        raise ValueError("Expected a non-empty rectangular grid")
    bad = set("".join(grid)) - set("#.") - set(SHAPES)
    if bad:
        raise ValueError(f"Unknown tiles: {''.join(sorted(bad))}")
    return grid


class Board:
    """Sides between neighbouring traces, and the rules that decide them."""

    def __init__(self, grid: list[str], single_loop: bool):
        self.grid = grid
        self.h, self.w = h, w = len(grid), len(grid[0])
        self.single_loop = single_loop
        # Tiles are numbered r*w + c. sides[i][d] is the side id of tile i in
        # direction d, or None at the border / next to an obstruction.
        self.ends: list[tuple[int, int]] = []  # side id -> its two tiles
        self.sides: list[list[int | None]] = [[None] * 4 for _ in range(h * w)]
        for r in range(h):
            for c in range(w):
                for d in (1, 2):  # right and down, so each side is created once
                    nr, nc = r + DR[d], c + DC[d]
                    if nr < h and nc < w and grid[r][c] != "#" and grid[nr][nc] != "#":
                        a, b = r * w + c, nr * w + nc
                        self.sides[a][d] = self.sides[b][(d + 2) % 4] = len(self.ends)
                        self.ends.append((a, b))
        self.value = [UNKNOWN] * len(self.ends)
        self.traces = [i for i in range(h * w) if grid[i // w][i % w] != "#"]
        self.yes = [0] * (h * w)
        self.unknown = [sum(s is not None for s in self.sides[i]) for i in range(h * w)]
        # Paths of "yes" sides: for a path end, other_end is the far end and
        # length the number of tiles. A lone tile is a path of length 1.
        self.other_end = list(range(h * w))
        self.length = [1] * (h * w)
        self.closed = False
        self.queue = list(self.traces)

    def where(self, i: int) -> str:
        return f"row {i // self.w + 1}, column {i % self.w + 1}"

    def set_side(self, s: int, value: int) -> None:
        if self.value[s] != UNKNOWN:
            if self.value[s] != value:
                raise ValueError(f"Contradiction at {self.where(self.ends[s][0])}")
            return
        a, b = self.ends[s]
        self.value[s] = value
        self.unknown[a] -= 1
        self.unknown[b] -= 1
        self.queue += (a, b)
        if value == YES:
            self.yes[a] += 1
            self.yes[b] += 1
            if self.single_loop:
                self.join(a, b)

    def join(self, a: int, b: int) -> None:
        """Track paths for part 2: a and b were just connected."""
        ea, eb = self.other_end[a], self.other_end[b]
        if ea == b:  # a and b are the two ends of one path: it closes a loop
            if self.length[a] != len(self.traces):
                raise ValueError(f"Loop without all traces closes at {self.where(a)}")
            self.closed = True
            return
        length = self.length[ea] + self.length[eb]
        self.other_end[ea], self.other_end[eb] = eb, ea
        self.length[ea] = self.length[eb] = length
        if length < len(self.traces):
            # The new path's two ends must not be joined directly. (For a path of
            # two tiles, the side between them is the one just set to yes.)
            for s in self.sides[ea]:
                if s is not None and self.value[s] == UNKNOWN and eb in self.ends[s]:
                    self.set_side(s, NO)

    def propagate(self) -> None:
        while self.queue:
            i = self.queue.pop()
            yes, unknown = self.yes[i], self.unknown[i]
            if yes > 2 or yes + unknown < 2:
                raise ValueError(f"No valid shape at {self.where(i)}")
            if unknown and (yes == 2 or yes + unknown == 2):
                value = NO if yes == 2 else YES
                for s in self.sides[i]:
                    if s is not None and self.value[s] == UNKNOWN:
                        self.set_side(s, value)

    def solve(self) -> list[list[str]]:
        """Apply the known traces and the rules; return the grid with deduced shapes."""
        for i in self.traces:
            tile = self.grid[i // self.w][i % self.w]
            if tile in SHAPES:
                for d in range(4):
                    s = self.sides[i][d]
                    if s is not None:
                        self.set_side(s, YES if d in SHAPES[tile] else NO)
                    elif d in SHAPES[tile]:
                        raise ValueError(f"Trace at {self.where(i)} connects to nothing")
        self.propagate()

        result = [list(row) for row in self.grid]
        for i in self.traces:
            values = [NO if s is None else self.value[s] for s in self.sides[i]]
            if UNKNOWN not in values:
                result[i // self.w][i % self.w] = SHAPE_OF[tuple(d for d in range(4) if values[d] == YES)]
        return result


def print_time(grid: list[list[str]]) -> int:
    return sum(
        BASE_TIME[tile] * (1 + r + 1000 * c)
        for r, row in enumerate(grid)
        for c, tile in enumerate(row)
        if tile in BASE_TIME
    )


def deduce(grid: list[str]) -> list[list[str]]:
    return Board(grid, single_loop=False).solve()


def repair(grid: list[str]) -> list[list[str]]:
    board = Board(grid, single_loop=True)
    result = board.solve()
    if UNKNOWN in board.value or not board.closed:
        undecided = board.value.count(UNKNOWN)
        raise ValueError(f"The rules leave {undecided} sides undecided; no single loop found")
    return result


def part1(text: str) -> int:
    return print_time(deduce(parse(text)))


def part2(text: str) -> int:
    return print_time(repair(parse(text)))
