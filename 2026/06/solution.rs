//! Day 06: Obscured Airfield.
//!
//! The lights form a square grid, described only by their wire connections.
//! Part 1: the ID of the light in the middle of the grid.
//! Part 2: rotate/flip the grid so lights 1, 2 and 3 land on given coordinates;
//! where does light 2026 end up?

use std::collections::{HashMap, HashSet, VecDeque};

/// Undirected graph: light ID -> IDs of the lights it is wired to.
type Graph = HashMap<u64, HashSet<u64>>;
type Point = (i64, i64);

/// Part 2: where lights 1, 2 and 3 must go, and the light to find.
const ANCHORS: [(u64, Point); 3] = [(1, (47, 30)), (2, (29, 59)), (3, (56, 35))];
const TARGET: u64 = 2026;

/// The 8 rotations and reflections of a square, as (a, b, c, d) for
/// (x, y) -> (a*x + b*y, c*x + d*y).
const SYMMETRIES: [(i64, i64, i64, i64); 8] = [
    // rotations
    (1, 0, 0, 1),
    (0, -1, 1, 0),
    (-1, 0, 0, -1),
    (0, 1, -1, 0),
    // reflections
    (1, 0, 0, -1),
    (-1, 0, 0, 1),
    (0, 1, 1, 0),
    (0, -1, -1, 0),
];

fn parse(input: &str) -> Result<Graph, String> {
    let mut graph = Graph::new();
    for line in input.lines().map(str::trim).filter(|l| !l.is_empty()) {
        let (light, others) = line
            .split_once('-')
            .ok_or_else(|| format!("Missing '-' in line: {line:?}"))?;
        let id = |s: &str| {
            s.trim()
                .parse::<u64>()
                .map_err(|_| format!("Not a light ID in line: {line:?}"))
        };
        let a = id(light)?;
        // A light may have no connections listed on its own line.
        graph.entry(a).or_default();
        for other in others.split(',').filter(|o| !o.trim().is_empty()) {
            let b = id(other)?;
            graph.entry(a).or_default().insert(b);
            graph.entry(b).or_default().insert(a);
        }
    }
    if graph.is_empty() {
        return Err("No lights found in input".to_string());
    }
    Ok(graph)
}

/// Breadth-first search: fewest wires from `start` to every light.
fn distances(graph: &Graph, start: u64) -> HashMap<u64, i64> {
    let mut dist = HashMap::from([(start, 0)]);
    let mut queue = VecDeque::from([start]);
    while let Some(light) = queue.pop_front() {
        let next = dist[&light] + 1;
        for &neighbor in &graph[&light] {
            dist.entry(neighbor).or_insert_with(|| {
                queue.push_back(neighbor);
                next
            });
        }
    }
    dist
}

/// Grid side length and an (x, y) position for every light.
///
/// Corner A goes at (0, 0) and a corner B on the same edge at (n-1, 0). In a
/// grid, the wire distance is the x difference plus the y difference, so
/// dist_A = x + y and dist_B = (n-1-x) + y, which gives x and y. The result is
/// the real grid up to rotation and reflection.
fn layout(graph: &Graph) -> Result<(i64, HashMap<u64, Point>), String> {
    let side = graph.len().isqrt();
    if side * side != graph.len() {
        return Err(format!("{} lights don't form a square grid", graph.len()));
    }
    let side = side as i64;
    if side == 1 {
        return Ok((1, HashMap::from([(*graph.keys().next().unwrap(), (0, 0))])));
    }

    let mut corners: Vec<u64> = graph
        .iter()
        .filter(|(_, wires)| wires.len() == 2)
        .map(|(&light, _)| light)
        .collect();
    corners.sort_unstable();
    if corners.len() != 4 {
        return Err(format!(
            "Expected 4 corner lights (2 wires each), found {}",
            corners.len()
        ));
    }
    let from_a = distances(graph, corners[0]);
    // The corners on the same edge as A are n-1 away, the opposite one 2(n-1).
    let b = *corners
        .iter()
        .find(|c| from_a.get(c) == Some(&(side - 1)))
        .ok_or("No corner on the same edge as the first corner")?;
    let from_b = distances(graph, b);

    let mut positions = HashMap::new();
    for &light in graph.keys() {
        let dist_a = *from_a
            .get(&light)
            .ok_or_else(|| format!("Light {light} is not connected to the grid"))?;
        let twice_x = dist_a - from_b[&light] + side - 1;
        let (x, y) = (twice_x / 2, dist_a - twice_x / 2);
        if twice_x % 2 != 0 || !(0..side).contains(&x) || !(0..side).contains(&y) {
            return Err(format!("Light {light} doesn't fit in the grid"));
        }
        positions.insert(light, (x, y));
    }

    // Check that it really is a grid: one light per position, wires between neighbors.
    if positions.values().collect::<HashSet<_>>().len() != positions.len() {
        return Err("Two lights got the same grid position".to_string());
    }
    for (light, wires) in graph {
        let (x1, y1) = positions[light];
        for other in wires {
            let (x2, y2) = positions[other];
            if (x1 - x2).abs() + (y1 - y2).abs() != 1 {
                return Err(format!(
                    "Wire {light}-{other} doesn't join neighboring lights"
                ));
            }
        }
    }
    Ok((side, positions))
}

fn middle(graph: &Graph) -> Result<u64, String> {
    let (side, positions) = layout(graph)?;
    if side % 2 == 0 {
        return Err(format!("A {side}x{side} grid has no single middle light"));
    }
    let center = ((side - 1) / 2, (side - 1) / 2);
    Ok(positions
        .iter()
        .find(|(_, p)| **p == center)
        .map(|(&light, _)| light)
        .unwrap())
}

/// Where `light` ends up once the grid is placed so `anchors` match.
///
/// Tries every rotation/reflection M of the grid, moved so the first anchor
/// lands on its coordinates: position = anchor_1 + M * (grid_light - grid_1).
/// Connected lights stay 1 apart. The orientations that put all anchors in
/// place must agree on where `light` goes.
fn place(graph: &Graph, anchors: &[(u64, Point)], light: u64) -> Result<Point, String> {
    let (_, grid) = layout(graph)?;
    let missing: Vec<u64> = anchors
        .iter()
        .map(|&(lamp, _)| lamp)
        .chain([light])
        .filter(|lamp| !grid.contains_key(lamp))
        .collect();
    if !missing.is_empty() {
        return Err(format!("Lights not in the grid: {missing:?}"));
    }
    let (first, (fx, fy)) = anchors[0];
    let (gx, gy) = grid[&first];
    let transform = |(a, b, c, d): (i64, i64, i64, i64), lamp: u64| -> Point {
        let (dx, dy) = (grid[&lamp].0 - gx, grid[&lamp].1 - gy);
        (fx + a * dx + b * dy, fy + c * dx + d * dy)
    };

    let results: HashSet<Point> = SYMMETRIES
        .into_iter()
        .filter(|&m| anchors.iter().all(|&(lamp, p)| transform(m, lamp) == p))
        .map(|m| transform(m, light))
        .collect();
    match results.into_iter().collect::<Vec<_>>()[..] {
        [point] => Ok(point),
        ref found => Err(format!(
            "Expected one placement of light {light}, found {}",
            found.len()
        )),
    }
}

pub fn part1(input: &str) -> Result<Option<u64>, String> {
    Ok(Some(middle(&parse(input)?)?))
}

pub fn part2(input: &str) -> Result<Option<String>, String> {
    let (x, y) = place(&parse(input)?, &ANCHORS, TARGET)?;
    Ok(Some(format!("{x},{y}")))
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE: &str = "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3";

    #[test]
    fn example_part1() {
        assert_eq!(part1(EXAMPLE), Ok(Some(6)));
    }

    #[test]
    fn example_corner_distances() {
        // 4--9--2
        // |  |  |
        // 1--6--5
        // |  |  |
        // 3--8--7
        let graph = parse(EXAMPLE).unwrap();
        let dist = distances(&graph, 4);
        let expected = [
            (4, 0),
            (9, 1),
            (1, 1),
            (2, 2),
            (6, 2),
            (3, 2),
            (5, 3),
            (8, 3),
            (7, 4),
        ];
        assert_eq!(dist, HashMap::from(expected));
    }

    #[test]
    fn example_layout_is_a_grid() {
        let (side, positions) = layout(&parse(EXAMPLE).unwrap()).unwrap();
        assert_eq!(side, 3);
        // Corner 2 is the smallest corner ID, so it goes at (0, 0).
        assert_eq!(positions[&2], (0, 0));
        assert_eq!(positions[&6], (1, 1));
    }

    #[test]
    fn even_grid_has_no_middle() {
        assert!(part1("1-2,3\n4-2,3").is_err());
    }

    #[test]
    fn example_part2() {
        let anchors = [(1, (11, 20)), (2, (10, 22)), (3, (12, 20))];
        assert_eq!(place(&parse(EXAMPLE).unwrap(), &anchors, 7), Ok((12, 22)));
    }
}
