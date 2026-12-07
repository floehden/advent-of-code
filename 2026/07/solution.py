"""Day 07: Lava Flows.

Part 1: resolve the location instructions and return the SHOVEL's coordinates.

Instructions come in three forms:
    X is at 123,456
    Y is -2,+8 from X
    Z is between X and Y
Many instructions are unrelated: some refer to locations that are never
defined, and some names are defined more than once (only one of those
definitions can actually be resolved). So instead of recursing from SHOVEL,
every instruction whose inputs are known is applied until nothing changes.

Part 2: return the coordinates of the location named X. X cannot be reached
by applying instructions one at a time, because it depends on locations that
are only fixed by several instructions together. So all instructions are
treated as one system of linear equations and solved exactly.
"""

import re
from fractions import Fraction

Point = tuple[int, int]

AT = re.compile(r"([A-Z]+) is at (-?\d+),(-?\d+)")
FROM = re.compile(r"([A-Z]+) is ([+-]?\d+),([+-]?\d+) from ([A-Z]+)")
BETWEEN = re.compile(r"([A-Z]+) is between ([A-Z]+) and ([A-Z]+)")


def parse(text: str) -> list[tuple]:
    rules = []
    for line in text.splitlines():
        line = line.strip()
        if not line:
            continue
        if m := AT.fullmatch(line):
            rules.append(("at", m[1], (int(m[2]), int(m[3]))))
        elif m := FROM.fullmatch(line):
            rules.append(("from", m[1], (int(m[2]), int(m[3])), m[4]))
        elif m := BETWEEN.fullmatch(line):
            rules.append(("between", m[1], m[2], m[3]))
        else:
            raise ValueError(f"Unknown instruction: {line!r}")
    return rules


def midpoint(a: Point, b: Point) -> Point:
    sx, sy = a[0] + b[0], a[1] + b[1]
    if sx % 2 or sy % 2:
        raise ValueError(f"Midpoint of {a} and {b} is not on whole coordinates")
    return sx // 2, sy // 2


def apply(rule: tuple, known: dict[str, Point]) -> Point | None:
    """Position this rule gives, or None if its inputs are not known yet."""
    match rule:
        case ("at", _, point):
            return point
        case ("from", _, (dx, dy), base) if base in known:
            x, y = known[base]
            return x + dx, y + dy
        case ("between", _, a, b) if a in known and b in known:
            return midpoint(known[a], known[b])
    return None


def resolve(rules: list[tuple]) -> dict[str, Point]:
    """Apply every resolvable rule until nothing changes (a fixed point)."""
    known: dict[str, Point] = {}
    pending = list(rules)
    progress = True
    while progress:
        progress = False
        still_pending = []
        for rule in pending:
            point = apply(rule, known)
            if point is None:
                still_pending.append(rule)
                continue
            progress = True
            name = rule[1]
            if name in known and known[name] != point:
                raise ValueError(f"Conflicting positions for {name}: {known[name]} and {point}")
            known[name] = point
        pending = still_pending
    return known


def part1(text: str) -> str:
    known = resolve(parse(text))
    if "SHOVEL" not in known:
        raise ValueError("The SHOVEL's location cannot be determined")
    x, y = known["SHOVEL"]
    return f"{x},{y}"


Equation = tuple[dict[str, int], int]  # sum(coeff * name) == constant


def equations(rules: list[tuple], axis: int) -> list[Equation]:
    """One linear equation per rule, for one coordinate (0 = x, 1 = y).

    N is at c            ->  N         = c
    N is d from B        ->  N - B     = d
    N is between A and B ->  2N - A - B = 0
    """
    result = []
    for rule in rules:
        match rule:
            case ("at", name, point):
                result.append(({name: 1}, point[axis]))
            case ("from", name, offset, base):
                result.append(({name: 1, base: -1}, offset[axis]))
            case ("between", name, a, b):
                coeffs = {name: 2}
                coeffs[a] = coeffs.get(a, 0) - 1
                coeffs[b] = coeffs.get(b, 0) - 1
                result.append(({k: v for k, v in coeffs.items() if v}, 0))
    return result


def solve_linear(eqs: list[Equation]) -> dict[str, Fraction]:
    """Gauss-Jordan elimination on sparse rows; returns all determined variables.

    `pivots` maps a variable to its row in reduced form: the pivot has
    coefficient 1 and the row contains no other pivot variable. A variable is
    determined if its row contains nothing else.
    """
    pivots: dict[str, tuple[dict[str, Fraction], Fraction]] = {}
    for coeffs, constant in eqs:
        row = {k: Fraction(v) for k, v in coeffs.items()}
        const = Fraction(constant)
        # Eliminate all known pivots from the new row. Pivot rows only contain
        # their own pivot plus free variables, so one pass is enough.
        for var in [v for v in row if v in pivots]:
            factor = row[var]
            pivot_row, pivot_const = pivots[var]
            for k, v in pivot_row.items():
                row[k] = row.get(k, 0) - factor * v
                if row[k] == 0:
                    del row[k]
            const -= factor * pivot_const
        if not row:
            if const != 0:
                raise ValueError("The instructions contradict each other")
            continue  # redundant equation
        var = min(row)
        factor = row[var]
        row = {k: v / factor for k, v in row.items()}
        const /= factor
        # Remove the new pivot from all existing pivot rows (keeps them reduced).
        for other, (other_row, other_const) in pivots.items():
            if var in other_row:
                g = other_row[var]
                for k, v in row.items():
                    other_row[k] = other_row.get(k, 0) - g * v
                    if other_row[k] == 0:
                        del other_row[k]
                pivots[other] = (other_row, other_const - g * const)
        pivots[var] = (row, const)
    return {var: const for var, (row, const) in pivots.items() if len(row) == 1}


def locate(rules: list[tuple], name: str) -> Point:
    coords = []
    for axis in (0, 1):
        value = solve_linear(equations(rules, axis)).get(name)
        if value is None:
            raise ValueError(f"The location of {name} cannot be determined")
        if value.denominator != 1:
            raise ValueError(f"{name} is not on whole coordinates: {value}")
        coords.append(int(value))
    return coords[0], coords[1]


def part2(text: str) -> str:
    x, y = locate(parse(text), "X")
    return f"{x},{y}"
