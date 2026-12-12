//! Day 11: Sprawling Warehouse.
//!
//! A program for a one-register machine: each line is `acc = acc + X` or
//! `acc = X - acc`, optionally followed by `if acc < Y` / `if acc > Y`.
//! Part 1: run it top to bottom with the accumulator starting at item 2026.
//! Part 2: the program really maps locations to items; count every integer
//! starting value that ends at 2026.

const ITEM: i64 = 2026;

#[derive(Debug, Clone, Copy, PartialEq)]
enum Op {
    /// `acc = acc + x`
    Add(i64),
    /// `acc = x - acc`
    SubFrom(i64),
}

#[derive(Debug, Clone, Copy, PartialEq)]
enum Cond {
    Always,
    Less(i64),
    Greater(i64),
}

#[derive(Debug, Clone, Copy, PartialEq)]
struct Instruction {
    op: Op,
    cond: Cond,
}

fn parse_line(line: &str) -> Option<Instruction> {
    let rest = line.strip_prefix("acc = ")?;
    let (expr, cond) = match rest.split_once(" if acc ") {
        Some((expr, cond)) => (expr, Some(cond)),
        None => (rest, None),
    };
    let op = if let Some(x) = expr.strip_prefix("acc + ") {
        Op::Add(x.parse().ok()?)
    } else {
        Op::SubFrom(expr.strip_suffix(" - acc")?.parse().ok()?)
    };
    let cond = match cond {
        None => Cond::Always,
        Some(c) => match c.split_once(' ')? {
            ("<", y) => Cond::Less(y.parse().ok()?),
            (">", y) => Cond::Greater(y.parse().ok()?),
            _ => return None,
        },
    };
    Some(Instruction { op, cond })
}

fn parse(input: &str) -> Result<Vec<Instruction>, String> {
    let program: Vec<Instruction> = input
        .lines()
        .map(str::trim)
        .filter(|line| !line.is_empty())
        .map(|line| parse_line(line).ok_or_else(|| format!("Unknown instruction: {line:?}")))
        .collect::<Result<_, _>>()?;
    if program.is_empty() {
        return Err("No instructions found in input".to_string());
    }
    Ok(program)
}

/// The accumulator after running every instruction once, top to bottom.
fn run(program: &[Instruction], mut acc: i64) -> Result<i64, String> {
    for ins in program {
        let applies = match ins.cond {
            Cond::Always => true,
            Cond::Less(y) => acc < y,
            Cond::Greater(y) => acc > y,
        };
        if applies {
            acc = match ins.op {
                Op::Add(x) => acc.checked_add(x),
                Op::SubFrom(x) => x.checked_sub(acc),
            }
            .ok_or("Accumulator overflowed i64")?;
        }
    }
    Ok(acc)
}

/// Part 2 counts over all integers. "Infinity" is 2^62; `LIMIT` keeps every
/// real breakpoint far away from it (each instruction moves the infinite ends
/// by at most |X|).
const INF: i64 = 1 << 62;
const LIMIT: i64 = 1 << 60;

/// One piece of a step function over the integers: every value from `lo` to
/// `hi` (inclusive) has `count`. Values not in any piece have count 0.
#[derive(Debug, Clone, Copy, PartialEq)]
struct Piece {
    lo: i64,
    hi: i64,
    count: u64,
}

/// Sum overlapping pieces into sorted, disjoint pieces.
fn add_pieces(pieces: &[Piece]) -> Result<Vec<Piece>, String> {
    let mut bounds: Vec<i64> = pieces.iter().flat_map(|p| [p.lo, p.hi + 1]).collect();
    bounds.sort_unstable();
    bounds.dedup();
    let mut result: Vec<Piece> = Vec::new();
    for w in bounds.windows(2) {
        let (start, end) = (w[0], w[1] - 1);
        let mut count: u64 = 0;
        for p in pieces.iter().filter(|p| p.lo <= start && end <= p.hi) {
            count = count.checked_add(p.count).ok_or("Count overflowed u64")?;
        }
        if count == 0 {
            continue;
        }
        match result.last_mut() {
            // Merge with an equal neighbor.
            Some(last) if last.hi == start - 1 && last.count == count => last.hi = end,
            _ => result.push(Piece {
                lo: start,
                hi: end,
                count,
            }),
        }
    }
    Ok(result)
}

/// Counts after one instruction, from the counts before it.
///
/// Values where the condition fails keep their count. Values where it holds
/// move: `acc + x` shifts a piece, `x - acc` mirrors it. Moved and kept pieces
/// can overlap; their counts add up.
fn step(pieces: &[Piece], ins: &Instruction) -> Result<Vec<Piece>, String> {
    let mut result = Vec::new();
    for &Piece { lo, hi, count } in pieces {
        let (applied, kept) = match ins.cond {
            Cond::Less(y) => ((lo, hi.min(y - 1)), (lo.max(y), hi)),
            Cond::Greater(y) => ((lo.max(y + 1), hi), (lo, hi.min(y))),
            Cond::Always => ((lo, hi), (1, 0)), // nothing kept
        };
        if kept.0 <= kept.1 {
            result.push(Piece {
                lo: kept.0,
                hi: kept.1,
                count,
            });
        }
        let (a, b) = applied;
        if a <= b {
            let (lo, hi) = match ins.op {
                Op::Add(x) => (a + x, b + x),
                Op::SubFrom(x) => (x - b, x - a),
            };
            result.push(Piece { lo, hi, count });
        }
    }
    add_pieces(&result)
}

/// How many starting values (any integer) make the program return `output`.
fn count_inputs(program: &[Instruction], output: i64) -> Result<u64, String> {
    let mut size: u64 = 0;
    for ins in program {
        let (Op::Add(x) | Op::SubFrom(x)) = ins.op;
        let y = match ins.cond {
            Cond::Less(y) | Cond::Greater(y) => y.unsigned_abs(),
            Cond::Always => 0,
        };
        size = size.saturating_add(x.unsigned_abs()).saturating_add(y);
    }
    if size > LIMIT as u64 {
        return Err("Numbers in the program are too large for part 2".to_string());
    }
    // Before the first instruction: every value once.
    let mut pieces = vec![Piece {
        lo: -INF,
        hi: INF,
        count: 1,
    }];
    for ins in program {
        pieces = step(&pieces, ins)?;
    }
    Ok(pieces
        .iter()
        .filter(|p| p.lo <= output && output <= p.hi)
        .map(|p| p.count)
        .sum())
}

pub fn part1(input: &str) -> Result<Option<i64>, String> {
    Ok(Some(run(&parse(input)?, ITEM)?))
}

pub fn part2(input: &str) -> Result<Option<u64>, String> {
    // The program really maps location IDs to item numbers: count the
    // locations that give item 2026.
    Ok(Some(count_inputs(&parse(input)?, ITEM)?))
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE: &str = "\
acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359";

    #[test]
    fn instruction_examples() {
        let program = parse("acc = acc + -3\nacc = 93 - acc").unwrap();
        assert_eq!(run(&program[..1], 11), Ok(8));
        assert_eq!(run(&program, 11), Ok(85));

        let program = parse("acc = acc + 10 if acc < 100").unwrap();
        assert_eq!(run(&program, 90), Ok(100));
        assert_eq!(run(&program, 100), Ok(100)); // a second run does nothing
    }

    #[test]
    fn example_part1() {
        assert_eq!(part1(EXAMPLE), Ok(Some(3545)));
    }

    #[test]
    fn example_part2() {
        assert_eq!(part2(EXAMPLE), Ok(Some(40)));
    }

    #[test]
    fn example_part2_locations() {
        // The 40 locations from the task are exactly the ones that give 2026
        // (the range covers every possible solution, see below).
        let program = parse(EXAMPLE).unwrap();
        let found: Vec<i64> = (-30_000..30_000)
            .filter(|&v| run(&program, v) == Ok(ITEM))
            .collect();
        let expected = [
            412, 415, 416, 421, 422, 423, 424, 429, 430, 433, 438, 441, 442, 447, 448, 449, 450,
            455, 456, 459, 460, 463, 464, 469, 470, 471, 472, 477, 478, 481, 486, 489, 490, 495,
            496, 497, 498, 503, 504, 507,
        ];
        assert_eq!(found, expected);
    }

    #[test]
    fn counts_match_brute_force() {
        // For outputs near the example's, count_inputs agrees with trying all
        // starting values. Going backwards, each instruction moves a value by at
        // most |X|; the example's |X| add up to 22,821, so every solution for
        // an output below 4,000 lies inside -30,000..30,000.
        let program = parse(EXAMPLE).unwrap();
        let outputs: Vec<i64> = (-30_000..30_000)
            .map(|v| run(&program, v).unwrap())
            .collect();
        for target in (2000..4000).step_by(37) {
            let brute = outputs.iter().filter(|&&o| o == target).count() as u64;
            assert_eq!(count_inputs(&program, target), Ok(brute), "output {target}");
        }
    }

    #[test]
    fn unknown_instruction() {
        assert!(parse("acc = acc * 2").is_err());
    }
}
