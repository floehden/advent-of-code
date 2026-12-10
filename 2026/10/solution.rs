//! Day 10: Icy Expanse.
//!
//! Robots are interchangeable, so a region's answer is the cheapest assignment of
//! robots to distinct shelters, where the cost of a pair is the BFS distance in the
//! maze. Blocking never costs extra: when a robot's path is blocked by another
//! robot, the two can swap destinations, which keeps the total the same.
//!
//! The assignment is a DP over subsets of shelters: robot i (in a fixed order)
//! picks a shelter not yet in the subset.
//!
//! Part 2 (broadcast): every robot lives in its own walled compartment, so robots
//! never meet; each one is a small automaton (tile = state, move = input) and we
//! need the shortest move sequence that leaves all of them in a shelter. That's an
//! A* search over the joint positions. Its heuristic is the exact answer for the
//! hardest *pair* of robots, precomputed by a backward BFS for every pair.

use std::collections::VecDeque;

const INF: u64 = u64::MAX;

fn parse(input: &str) -> Result<Vec<Vec<Vec<u8>>>, String> {
    let text = input.replace('\r', "");
    let mut regions = Vec::new();
    for block in text.trim().split("\n\n") {
        let grid: Vec<Vec<u8>> = block
            .lines()
            .map(str::trim)
            .filter(|l| !l.is_empty())
            .map(|l| l.as_bytes().to_vec())
            .collect();
        if let Some(&t) = grid.iter().flatten().find(|t| !b"#.@S".contains(t)) {
            return Err(format!("Unknown tile: {}", t as char));
        }
        regions.push(grid);
    }
    Ok(regions)
}

/// BFS distances from `start` to every tile (`INF` if unreachable).
fn distances(grid: &[Vec<u8>], start: (usize, usize)) -> Vec<Vec<u64>> {
    let mut dist: Vec<Vec<u64>> = grid.iter().map(|row| vec![INF; row.len()]).collect();
    dist[start.0][start.1] = 0;
    let mut queue = VecDeque::from([start]);
    while let Some((r, c)) = queue.pop_front() {
        let d = dist[r][c];
        for (nr, nc) in [(r.wrapping_sub(1), c), (r + 1, c), (r, c.wrapping_sub(1)), (r, c + 1)] {
            if nr < grid.len() && nc < grid[nr].len() && grid[nr][nc] != b'#' && dist[nr][nc] == INF {
                dist[nr][nc] = d + 1;
                queue.push_back((nr, nc));
            }
        }
    }
    dist
}

fn min_instructions(grid: &[Vec<u8>]) -> Result<u64, String> {
    let find = |ch: u8| -> Vec<(usize, usize)> {
        let mut found = Vec::new();
        for (r, row) in grid.iter().enumerate() {
            for (c, &t) in row.iter().enumerate() {
                if t == ch {
                    found.push((r, c));
                }
            }
        }
        found
    };
    let (robots, shelters) = (find(b'@'), find(b'S'));
    if robots.len() > shelters.len() {
        return Err(format!("{} robots but only {} shelters", robots.len(), shelters.len()));
    }

    // cost[i][j]: instructions for robot i to reach shelter j
    let from_shelter: Vec<Vec<Vec<u64>>> = shelters.iter().map(|&s| distances(grid, s)).collect();
    let cost: Vec<Vec<u64>> =
        robots.iter().map(|&(r, c)| from_shelter.iter().map(|d| d[r][c]).collect()).collect();

    // best[mask]: cheapest way to place the first popcount(mask) robots on the shelters in mask
    let n = shelters.len();
    let mut best = vec![INF; 1 << n];
    best[0] = 0;
    for mask in 0..1usize << n {
        let i = mask.count_ones() as usize;
        if best[mask] == INF || i == robots.len() {
            continue;
        }
        for j in 0..n {
            if mask >> j & 1 == 0 && cost[i][j] != INF {
                let new = mask | 1 << j;
                best[new] = best[new].min(best[mask] + cost[i][j]);
            }
        }
    }

    let result = (0..1usize << n)
        .filter(|m| m.count_ones() as usize == robots.len())
        .map(|m| best[m])
        .min()
        .unwrap_or(INF);
    if result == INF {
        return Err("Not every robot can reach its own shelter".into());
    }
    Ok(result)
}

pub fn part1(input: &str) -> Result<Option<u64>, String> {
    let mut product: u64 = 1;
    for grid in parse(input)? {
        product = product.checked_mul(min_instructions(&grid)?).ok_or("Product overflows u64")?;
    }
    Ok(Some(product))
}

// ---------------------------------------------------------------- part 2

/// Up, down, left, right.
const MOVES: [(isize, isize); 4] = [(-1, 0), (1, 0), (0, -1), (0, 1)];

/// One robot's compartment as a small automaton: tiles are states, moves are inputs.
struct Robot {
    tiles: Vec<(usize, usize)>,
    start: usize,
    /// step[x][d]: tile after broadcasting move d (a blocked robot stays put)
    step: Vec<[usize; 4]>,
    shelter: Vec<bool>,
    /// back[d][x]: tiles that move d takes to x
    back: [Vec<Vec<usize>>; 4],
}

impl Robot {
    fn new(grid: &[Vec<u8>], start: (usize, usize)) -> Robot {
        let dist = distances(grid, start);
        let mut tiles = Vec::new();
        let mut index: Vec<Vec<usize>> = grid.iter().map(|row| vec![usize::MAX; row.len()]).collect();
        for (r, row) in dist.iter().enumerate() {
            for (c, &d) in row.iter().enumerate() {
                if d != INF {
                    index[r][c] = tiles.len();
                    tiles.push((r, c));
                }
            }
        }
        let step: Vec<[usize; 4]> = tiles
            .iter()
            .map(|&(r, c)| {
                MOVES.map(|(dr, dc)| {
                    let (nr, nc) = (r.wrapping_add_signed(dr), c.wrapping_add_signed(dc));
                    match index.get(nr).and_then(|row| row.get(nc)) {
                        Some(&i) if i != usize::MAX => i,
                        _ => index[r][c],
                    }
                })
            })
            .collect();
        let mut back: [Vec<Vec<usize>>; 4] = std::array::from_fn(|_| vec![Vec::new(); tiles.len()]);
        for (x, row) in step.iter().enumerate() {
            for (d, &y) in row.iter().enumerate() {
                back[d][y].push(x);
            }
        }
        Robot {
            start: index[start.0][start.1],
            shelter: tiles.iter().map(|&(r, c)| grid[r][c] == b'S').collect(),
            tiles,
            step,
            back,
        }
    }
}

/// dist[x * b.len + y]: fewest broadcasts to put both robots in shelters, from a on
/// tile x and b on tile y (u32::MAX if impossible). Backward BFS from all goal pairs.
fn pair_distances(a: &Robot, b: &Robot) -> Vec<u32> {
    let m = b.tiles.len();
    let mut dist = vec![u32::MAX; a.tiles.len() * m];
    let mut queue = VecDeque::new();
    for x in 0..a.tiles.len() {
        for y in 0..m {
            if a.shelter[x] && b.shelter[y] {
                dist[x * m + y] = 0;
                queue.push_back((x, y));
            }
        }
    }
    while let Some((x, y)) = queue.pop_front() {
        let next = dist[x * m + y] + 1;
        for d in 0..4 {
            for &px in &a.back[d][x] {
                for &py in &b.back[d][y] {
                    if dist[px * m + py] == u32::MAX {
                        dist[px * m + py] = next;
                        queue.push_back((px, py));
                    }
                }
            }
        }
    }
    dist
}

fn broadcast_instructions(grid: &[Vec<u8>]) -> Result<u64, String> {
    use std::cmp::Reverse;
    use std::collections::{BinaryHeap, HashMap};

    let mut robots = Vec::new();
    for (r, row) in grid.iter().enumerate() {
        for (c, &t) in row.iter().enumerate() {
            if t == b'@' {
                robots.push(Robot::new(grid, (r, c)));
            }
        }
    }
    for robot in &robots {
        if robot.tiles.iter().filter(|&&(r, c)| grid[r][c] == b'@').count() > 1 {
            return Err("Robots sharing a compartment are not supported".into());
        }
    }

    // Heuristic: the hardest pair of robots alone already needs this many broadcasts.
    let mut pairs = Vec::new();
    for i in 0..robots.len() {
        for j in i + 1..robots.len() {
            pairs.push((i, j, robots[j].tiles.len(), pair_distances(&robots[i], &robots[j])));
        }
    }
    let estimate = |state: &[usize]| -> Option<u32> {
        let mut best = 0;
        for (i, j, m, dist) in &pairs {
            let d = dist[state[*i] * m + state[*j]];
            if d == u32::MAX {
                return None; // this pair can never finish together
            }
            best = best.max(d);
        }
        Some(best)
    };

    let start: Vec<usize> = robots.iter().map(|r| r.start).collect();
    let impossible = || "The robots can never all be in shelters at once".to_string();
    let h = estimate(&start).ok_or_else(impossible)?;
    // A*; ties go to the deeper state. The heuristic is consistent, so the first
    // goal popped is optimal. Heap entries: (f, deeper first, g, state).
    let mut best_g: HashMap<Vec<usize>, u32> = HashMap::from([(start.clone(), 0)]);
    let mut heap = BinaryHeap::from([Reverse((h, Reverse(0u32), start))]);
    while let Some(Reverse((_, Reverse(g), state))) = heap.pop() {
        if best_g[&state] < g {
            continue;
        }
        if robots.iter().zip(&state).all(|(robot, &x)| robot.shelter[x]) {
            return Ok(g as u64);
        }
        for d in 0..4 {
            let next: Vec<usize> = robots.iter().zip(&state).map(|(robot, &x)| robot.step[x][d]).collect();
            if best_g.get(&next).is_some_and(|&old| old <= g + 1) {
                continue;
            }
            if let Some(h) = estimate(&next) {
                best_g.insert(next.clone(), g + 1);
                heap.push(Reverse((g + 1 + h, Reverse(g + 1), next)));
            }
        }
    }
    Err(impossible())
}

pub fn part2(input: &str) -> Result<Option<u64>, String> {
    let mut product: u64 = 1;
    for grid in parse(input)? {
        product = product.checked_mul(broadcast_instructions(&grid)?).ok_or("Product overflows u64")?;
    }
    Ok(Some(product))
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE: &str = "\
###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################

#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################

#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################
";

    #[test]
    fn example_regions() {
        let regions = parse(EXAMPLE).unwrap();
        let costs: Vec<u64> = regions.iter().map(|g| min_instructions(g).unwrap()).collect();
        assert_eq!(costs, [28, 36, 48]);
    }

    #[test]
    fn example_part1() {
        assert_eq!(part1(EXAMPLE), Ok(Some(48384)));
    }

    #[test]
    fn example_broadcast_regions() {
        let regions = parse(EXAMPLE).unwrap();
        let costs: Vec<u64> = regions.iter().map(|g| broadcast_instructions(g).unwrap()).collect();
        assert_eq!(costs, [21, 16, 34]);
    }

    #[test]
    fn example_part2() {
        assert_eq!(part2(EXAMPLE), Ok(Some(11424)));
    }
}
