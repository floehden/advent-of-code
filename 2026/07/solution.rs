//! Day 07: Lava Flows.
//!
//! Part 1: resolve the location instructions and return the SHOVEL's coordinates.
//!
//! Instructions come in three forms:
//!     X is at 123,456
//!     Y is -2,+8 from X
//!     Z is between X and Y
//! Many instructions are unrelated: some refer to locations that are never
//! defined, and some names are defined more than once (only one of those
//! definitions can actually be resolved). So instead of recursing from SHOVEL,
//! every instruction whose inputs are known is applied until nothing changes.
//!
//! Part 2: return the coordinates of the location named X. X cannot be reached
//! by applying instructions one at a time, because it depends on locations that
//! are only fixed by several instructions together. So all instructions are
//! treated as one system of linear equations and solved exactly.

use std::collections::{BTreeMap, HashMap};
use std::ops::{Add, Div, Mul, Sub};

type Point = (i64, i64);

enum Rule<'a> {
    At(&'a str, Point),
    From(&'a str, Point, &'a str),
    Between(&'a str, &'a str, &'a str),
}

impl Rule<'_> {
    fn name(&self) -> &str {
        match self {
            Rule::At(name, _) | Rule::From(name, _, _) | Rule::Between(name, _, _) => name,
        }
    }
}

fn parse_point(text: &str) -> Option<Point> {
    let (x, y) = text.split_once(',')?;
    Some((x.parse().ok()?, y.parse().ok()?))
}

fn parse_line(line: &str) -> Option<Rule<'_>> {
    let (name, rest) = line.split_once(" is ")?;
    if let Some(point) = rest.strip_prefix("at ") {
        return Some(Rule::At(name, parse_point(point)?));
    }
    if let Some(pair) = rest.strip_prefix("between ") {
        let (a, b) = pair.split_once(" and ")?;
        return Some(Rule::Between(name, a, b));
    }
    let (offset, base) = rest.split_once(" from ")?;
    Some(Rule::From(name, parse_point(offset)?, base))
}

fn parse(input: &str) -> Result<Vec<Rule<'_>>, String> {
    input
        .lines()
        .map(str::trim)
        .filter(|line| !line.is_empty())
        .map(|line| parse_line(line).ok_or(format!("Unknown instruction: {line:?}")))
        .collect()
}

fn midpoint(a: Point, b: Point) -> Result<Point, String> {
    let (sx, sy) = (a.0 + b.0, a.1 + b.1);
    if sx % 2 != 0 || sy % 2 != 0 {
        return Err(format!("Midpoint of {a:?} and {b:?} is not on whole coordinates"));
    }
    Ok((sx / 2, sy / 2))
}

/// Position this rule gives, or `None` if its inputs are not known yet.
fn apply(rule: &Rule, known: &HashMap<&str, Point>) -> Result<Option<Point>, String> {
    Ok(match rule {
        Rule::At(_, point) => Some(*point),
        Rule::From(_, (dx, dy), base) => known.get(base).map(|&(x, y)| (x + dx, y + dy)),
        Rule::Between(_, a, b) => match (known.get(a), known.get(b)) {
            (Some(&pa), Some(&pb)) => Some(midpoint(pa, pb)?),
            _ => None,
        },
    })
}

/// Apply every resolvable rule until nothing changes (a fixed point).
fn resolve<'a>(rules: &[Rule<'a>]) -> Result<HashMap<&'a str, Point>, String> {
    let mut known: HashMap<&'a str, Point> = HashMap::new();
    let mut pending: Vec<&Rule<'a>> = rules.iter().collect();
    loop {
        let before = pending.len();
        let mut still_pending = Vec::new();
        for rule in pending {
            let Some(point) = apply(rule, &known)? else {
                still_pending.push(rule);
                continue;
            };
            let name: &'a str = match rule {
                Rule::At(n, _) | Rule::From(n, _, _) | Rule::Between(n, _, _) => n,
            };
            if let Some(&existing) = known.get(name) {
                if existing != point {
                    return Err(format!(
                        "Conflicting positions for {}: {existing:?} and {point:?}",
                        rule.name()
                    ));
                }
            }
            known.insert(name, point);
        }
        if still_pending.len() == before {
            return Ok(known);
        }
        pending = still_pending;
    }
}

pub fn part1(input: &str) -> Result<Option<String>, String> {
    let rules = parse(input)?;
    let known = resolve(&rules)?;
    let (x, y) = known
        .get("SHOVEL")
        .ok_or("The SHOVEL's location cannot be determined")?;
    Ok(Some(format!("{x},{y}")))
}

/// Exact fraction `num / den` with `den > 0`, always fully reduced.
/// The values in this puzzle stay small, so i128 is far more than enough.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
struct Ratio {
    num: i128,
    den: i128,
}

fn gcd(a: i128, b: i128) -> i128 {
    if b == 0 { a.abs() } else { gcd(b, a % b) }
}

impl Ratio {
    const ZERO: Ratio = Ratio { num: 0, den: 1 };

    fn new(num: i128, den: i128) -> Ratio {
        assert!(den != 0, "division by zero");
        let g = gcd(num, den).max(1) * den.signum();
        Ratio { num: num / g, den: den / g }
    }

    fn int(value: i64) -> Ratio {
        Ratio::new(value.into(), 1)
    }
}

impl Add for Ratio {
    type Output = Ratio;
    fn add(self, o: Ratio) -> Ratio {
        Ratio::new(self.num * o.den + o.num * self.den, self.den * o.den)
    }
}

impl Sub for Ratio {
    type Output = Ratio;
    fn sub(self, o: Ratio) -> Ratio {
        Ratio::new(self.num * o.den - o.num * self.den, self.den * o.den)
    }
}

impl Mul for Ratio {
    type Output = Ratio;
    fn mul(self, o: Ratio) -> Ratio {
        Ratio::new(self.num * o.num, self.den * o.den)
    }
}

impl Div for Ratio {
    type Output = Ratio;
    fn div(self, o: Ratio) -> Ratio {
        Ratio::new(self.num * o.den, self.den * o.num)
    }
}

/// A sparse linear row: variable -> coefficient. BTreeMap keeps the pivot
/// choice deterministic (smallest name first).
type Row<'a> = BTreeMap<&'a str, Ratio>;

/// One linear equation per rule, for one coordinate (0 = x, 1 = y):
///
/// - `N is at c`            ->  `N = c`
/// - `N is d from B`        ->  `N - B = d`
/// - `N is between A and B` ->  `2N - A - B = 0`
fn equations<'a>(rules: &[Rule<'a>], axis: usize) -> Vec<(Row<'a>, Ratio)> {
    let pick = |p: &Point| if axis == 0 { p.0 } else { p.1 };
    rules
        .iter()
        .map(|rule| {
            let mut row = Row::new();
            let mut add = |name: &'a str, c: i64| {
                let entry = row.entry(name).or_insert(Ratio::ZERO);
                *entry = *entry + Ratio::int(c);
            };
            let constant = match rule {
                Rule::At(n, p) => {
                    add(n, 1);
                    pick(p)
                }
                Rule::From(n, d, b) => {
                    add(n, 1);
                    add(b, -1);
                    pick(d)
                }
                Rule::Between(n, a, b) => {
                    add(n, 2);
                    add(a, -1);
                    add(b, -1);
                    0
                }
            };
            row.retain(|_, c| *c != Ratio::ZERO);
            (row, Ratio::int(constant))
        })
        .collect()
}

/// `target -= factor * source` on sparse rows, dropping zero entries.
fn subtract_scaled<'a>(target: &mut Row<'a>, factor: Ratio, source: &Row<'a>) {
    for (&k, &v) in source {
        let entry = target.entry(k).or_insert(Ratio::ZERO);
        *entry = *entry - factor * v;
        if *entry == Ratio::ZERO {
            target.remove(k);
        }
    }
}

/// Gauss-Jordan elimination on sparse rows; returns all determined variables.
///
/// `pivots` maps a variable to its row in reduced form: the pivot has
/// coefficient 1 and the row contains no other pivot variable. A variable is
/// determined if its row contains nothing else.
fn solve_linear<'a>(eqs: Vec<(Row<'a>, Ratio)>) -> Result<HashMap<&'a str, Ratio>, String> {
    let mut pivots: HashMap<&'a str, (Row<'a>, Ratio)> = HashMap::new();
    for (mut row, mut constant) in eqs {
        // Eliminate all known pivots. Pivot rows only contain their own pivot
        // plus free variables, so one pass is enough.
        let known: Vec<&str> = row.keys().copied().filter(|v| pivots.contains_key(v)).collect();
        for var in known {
            let factor = row[var];
            let (pivot_row, pivot_const) = &pivots[var];
            subtract_scaled(&mut row, factor, pivot_row);
            constant = constant - factor * *pivot_const;
        }
        let Some((&var, &factor)) = row.iter().next() else {
            if constant != Ratio::ZERO {
                return Err("The instructions contradict each other".into());
            }
            continue; // redundant equation
        };
        for coeff in row.values_mut() {
            *coeff = *coeff / factor;
        }
        constant = constant / factor;
        // Remove the new pivot from all existing pivot rows (keeps them reduced).
        for (other_row, other_const) in pivots.values_mut() {
            if let Some(&g) = other_row.get(var) {
                subtract_scaled(other_row, g, &row);
                *other_const = *other_const - g * constant;
            }
        }
        pivots.insert(var, (row, constant));
    }
    Ok(pivots
        .into_iter()
        .filter(|(_, (row, _))| row.len() == 1)
        .map(|(var, (_, constant))| (var, constant))
        .collect())
}

fn locate(rules: &[Rule], name: &str) -> Result<Point, String> {
    let mut coords = [0i64; 2];
    for (axis, coord) in coords.iter_mut().enumerate() {
        let value = *solve_linear(equations(rules, axis))?
            .get(name)
            .ok_or(format!("The location of {name} cannot be determined"))?;
        if value.den != 1 {
            return Err(format!("{name} is not on whole coordinates: {}/{}", value.num, value.den));
        }
        *coord = value.num as i64;
    }
    Ok((coords[0], coords[1]))
}

pub fn part2(input: &str) -> Result<Option<String>, String> {
    let (x, y) = locate(&parse(input)?, "X")?;
    Ok(Some(format!("{x},{y}")))
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE: &str = "A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B";

    #[test]
    fn example_part1() {
        assert_eq!(part1(EXAMPLE), Ok(Some("10185,13797".to_string())));
    }

    #[test]
    fn example_intermediate_points() {
        let rules = parse(EXAMPLE).unwrap();
        let known = resolve(&rules).unwrap();
        assert_eq!(known["B"], (10623, 13546));
        assert_eq!(known["D"], (10501, 13717));
        assert_eq!(known["C"], (10410, 13777));
        assert!(!known.contains_key("G"), "G depends on the undefined H");
    }

    #[test]
    fn linear_solver_matches_example() {
        let rules = parse(EXAMPLE).unwrap();
        assert_eq!(locate(&rules, "SHOVEL"), Ok((10185, 13797)));
        assert!(locate(&rules, "G").is_err(), "G depends on the undefined H");
    }

    #[test]
    fn part2_needs_simultaneous_equations() {
        // X = (A + Y) / 2 and Y = X + (4, 2): neither rule can be applied on its
        // own, but together they give X = A + (4, 2).
        let input = "A is at 10,20\nX is between A and Y\nY is +4,+2 from X";
        assert_eq!(part1(&format!("{input}\nSHOVEL is between A and A")), Ok(Some("10,20".into())));
        assert!(resolve(&parse(input).unwrap()).unwrap().get("X").is_none());
        assert_eq!(part2(input), Ok(Some("14,22".to_string())));
    }
}
