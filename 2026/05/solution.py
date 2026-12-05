"""Day 05: Rhythmic Factory.

Part 1: the sum of every distinct number a fancy microwave can display after
at most three button presses, starting from 0.
Part 2: the same for any number of presses, with a four-digit screen: a
button that would go above 9999 does nothing.
"""

import re

BUTTON = re.compile(r"\[([^\]]*)\]")
APPEND = re.compile(r"\d+")
MULTIPLY = re.compile(r"\*(\d+)")
DIVIDE = re.compile(r"/(\d+)")
REPLACE = re.compile(r"(\d+)->(\d+)")

# A button is a tuple: ("append", "9"), ("mul", 9), ("div", 2),
# ("replace", "1", "9"), ("oct",) or ("bksp",).
Button = tuple


def parse_button(label: str) -> Button:
    label = label.strip()
    if APPEND.fullmatch(label):
        return ("append", label)
    if m := MULTIPLY.fullmatch(label):
        return ("mul", int(m[1]))
    if m := DIVIDE.fullmatch(label):
        if int(m[1]) == 0:
            raise ValueError("Button [/0] divides by zero")
        return ("div", int(m[1]))
    if m := REPLACE.fullmatch(label):
        return ("replace", m[1], m[2])
    if label in ("oct", "bksp"):
        return (label,)
    raise ValueError(f"Unknown button: [{label}]")


def parse(text: str) -> list[Button]:
    buttons = [parse_button(label) for label in BUTTON.findall(text)]
    if not buttons:
        raise ValueError("No buttons found in input")
    return buttons


def press(value: int, button: Button) -> int:
    """The displayed value after pressing `button` while `value` is shown."""
    match button:
        case ("append", digits):
            return int(digits) if value == 0 else int(f"{value}{digits}")
        case ("mul", factor):
            return value * factor
        case ("div", divisor):
            return value // divisor
        case ("replace", old, new):
            return int(str(value).replace(old, new))
        case ("oct",):
            return int(format(value, "o"))
        case ("bksp",):
            return value // 10
    raise ValueError(f"Unknown button: {button}")


def reachable(buttons: list[Button], presses: int | None = None, limit: int | None = None) -> set[int]:
    """Every value reachable from 0.

    `presses`: at most this many button presses (None = any number).
    `limit`: the largest value the screen can show; a button that would go
    above it does nothing (None = no limit).

    Breadth-first: each round presses every button on the values that were
    new in the previous round, until the press limit or until nothing new
    appears. A value seen earlier was reached with fewer presses, so its
    successors are already covered.
    """
    seen = {0}
    frontier = {0}
    round_ = 0
    while frontier and (presses is None or round_ < presses):
        results = {press(v, b) for v in frontier for b in buttons}
        if limit is not None:
            results = {r for r in results if r <= limit}  # the others do nothing
        frontier = results - seen
        seen |= frontier
        round_ += 1
    return seen


SCREEN_MAX = 9999  # the screen shows at most four digits in part 2


def part1(text: str) -> int:
    return sum(reachable(parse(text), presses=3))


def part2(text: str) -> int:
    return sum(reachable(parse(text), limit=SCREEN_MAX))
