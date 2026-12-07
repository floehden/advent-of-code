# Day 07: Lava Flows

[Puzzle on adventofcode.com](https://adventofcode.com/2026/day/7)

## Task (summary)

The puzzle input is a list of instructions describing named 2D locations. Each instruction has one of three forms:

| Form | Meaning |
|------|---------|
| `X is at 123,456` | X has fixed coordinates |
| `Y is -2,+8 from X` | Y is X moved by an offset |
| `Z is between X and Y` | Z is exactly halfway between X and Y |

- **Part 1:** follow the instructions to find the coordinates of the location `SHOVEL`, and give them as `x,y`.
- **Part 2:** find the coordinates of the location named `X` the same way.

The input contains many unrelated instructions. The full puzzle text and the worked example are on the website.

## Input

The input is not in the repository (see `.gitignore`). Put your own puzzle input at `07/input.txt`.

## Solution

Code: [solution.py](./solution.py) · [solution.rs](./solution.rs) · [solution.go](./solution.go) ([tests](./solution_test.go))

### Run it

In WSL, from the `2026` folder:

```bash
python aoc.py 7                      # Python, both parts, uses 07/input.txt
cargo run -r -- 7 -p 2               # Rust, only part 2
go run . 7 -o results/day07.txt      # Go, also write the results to a file

cargo test day07                     # Rust example tests
go test ./07                         # Go example tests
```

### What the input really looks like

Before writing the solution, I checked the input. The "unrelated instructions" turn out to be more than just noise:

- **811 instructions, but only 615 different names.** 183 names are defined two or three times, even though the task calls names unique.
- **296 names are used but never defined.** Every instruction that depends on one of them, directly or indirectly, can never be resolved.
- **Only 239 locations can be computed step by step** (one instruction at a time). For every name with several definitions, at most one of them is resolvable that way, and no two resolvable definitions contradict each other. Solving all instructions together finds more; see part 2.
- **All computable midpoints land on whole coordinates**, so plain integers are enough.

Because of the duplicates, the obvious approach can go wrong: look up SHOVEL's definition and recurse into its inputs. It might pick the definition of a duplicated name that leads into a dead end, even though another definition of the same name works.

### How part 1 works

Instead of starting at SHOVEL, the solution computes **everything that can be computed**. This is a fixed-point loop:

1. **Parse** each line into one of three rule types: `at`, `from` or `between`. Unknown lines are an error.
2. **Apply what you can**: go through all pending rules. A rule can be applied once all its inputs are known:
   - `at` always can
   - `from` once its base is known
   - `between` once both ends are known

   Applying it stores the result under the rule's name.
3. **Repeat** step 2 with the rules that are still pending, until a full pass changes nothing. What's left depends on undefined names (or on a cycle) and can never be resolved.
4. **Read off** `SHOVEL`. If it's still unknown, that's an error.

Safety checks along the way:

- **Conflicting definitions:** if a name gets a second position that differs from the first, the program stops with an error instead of silently picking one.
- **Half coordinates:** if a midpoint would not be on whole coordinates (the sum of the two values is odd), the program also stops with an error. Neither happens with the real input.

Example from the task, pass by pass:

| Pass | Newly known | Why |
|------|-------------|-----|
| 1 | A, E, F | fixed positions |
| 1 | B = 10623,13546 | `+17,-161` from A, which is already known in the same pass |
| 1 | D = 10501,13717 | halfway between E and B |
| 2 | C = 10410,13777 | `-91,+60` from D (C's line comes before D's, so it waits one pass) |
| 2 | SHOVEL = **10185,13797** | halfway between F and C |
| 3 | nothing | G depends on H, which is never defined: done |

The midpoint is computed as `(a + b) / 2` per coordinate: `(10379 + 10623) / 2 = 10501`.

The three languages represent the rules differently:

| | Python | Rust | Go |
|---|--------|------|----|
| Rule | tuple, read with `match` / `case` | `enum Rule` with three variants | struct with a `kind` field |
| Parsing | regular expressions | `split_once` | `strings.Cut` |
| Known positions | `dict[str, tuple]` | `HashMap<&str, (i64, i64)>` | `map[string]point` |

**Example check:** the example from the task is a unit test in Rust and Go. It checks the SHOVEL result, the intermediate points B, D and C, and that G stays unknown.

**Complexity:** each pass costs O(R) for `R` rules, and each pass that continues resolves at least one rule. That gives O(R²) in the worst case; in practice the loop needs only a few passes. With 811 rules it takes about 1 ms.

### Why part 2 needs a different approach

`X` is defined only once: `X is -117,+134 from PSV`. But `PSV` itself is never defined, so the part 1 approach never finds X. Not even running every instruction backwards helps (e.g. `Y is d from X` → `X = Y − d`): that finds 314 locations, but still not X.

The reason is a chain like this one in the input:

```text
RGM    is -134,+45 from SFR
QFPCFP is +134,-45 from JVS
BRFSR  is between JVS and RGM
SSMV   is between QFPCFP and SFR
```

None of these lines gives a new location on its own, because each has more than one unknown. Together with the other instructions they still fix the positions exactly, just like a system of equations from school.

### How part 2 works

Every instruction is a **linear equation**. The x and y coordinates are independent, so they are solved separately with the same method:

| Instruction | Equation (per coordinate) |
|-------------|---------------------------|
| `N is at c` | `N = c` |
| `N is d from B` | `N − B = d` |
| `N is between A and B` | `2N − A − B = 0` |

The 811 instructions become 811 equations in 911 unknowns (every name that appears). The system is solved with **Gauss-Jordan elimination**:

1. **Reduce the new equation**: subtract known pivot rows so that no already-solved variable is left in it.
2. **Empty equation?** If nothing is left, the equation was redundant (fine) or contradicts the others (error: the constant isn't 0).
3. **New pivot**: otherwise pick one variable of the equation as a new pivot, scale it to coefficient 1, and remove it from all earlier pivot rows.
4. **Read off the result**: a location is **determined** if its pivot row contains nothing but itself, i.e. `X = 10292`. If X's row still contains other variables, X is not fixed by the instructions, which is an error.

Extra instructions don't hurt: duplicate definitions that agree are just redundant equations, and dead ends only add variables that stay undetermined.

Details:

- **Exact fractions**: during elimination, values like `½` can appear, so the solver computes with fractions instead of floating point numbers. That way there are no rounding errors. At the end it checks that X has whole coordinates.
- **Sparse rows**: each equation mentions at most 3 names, so rows are stored as `name → coefficient` maps instead of 911-wide arrays.
- **What it finds**: 623 locations are determined, including SHOVEL with the same result as part 1, and **no equation contradicts another**.

Small example that only the linear solver can do:

```text
A is at 10,20
X is between A and Y
Y is +4,+2 from X
```

`X = (A + Y) / 2` and `Y = X + (4,2)` → `2X = A + X + (4,2)` → `X = A + (4,2) = 14,22`. Both instructions about X need the other one first, so the step-by-step approach is stuck.

Fractions in the three languages:

| Python | Rust | Go |
|--------|------|----|
| `fractions.Fraction` | own small `Ratio` type (`i128` numerator/denominator, always reduced) | `math/big.Rat` |

**Tests:** in Rust and Go, the linear solver must find the example's SHOVEL (10185,13797) and must not find G. The small example above must give `14,22`, which the part 1 approach must not be able to find.

**Speed:** about 35 ms in Python, about 17 ms in Rust and Go.

### Answers

| Part | Answer |
|------|--------|
| 1 | 10044,11358 |
| 2 | 10292,14807 |
