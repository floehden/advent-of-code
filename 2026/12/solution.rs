//! Day 12: Unfathomable Workshop.
//!
//! Each room type has a template (a square grid of room names) and a maze (walls
//! and floor, with one door in the middle of each side). The workshop is room T's
//! template, expanded 8 times (every name replaced by that room's template), then
//! every name replaced by its maze.
//! Part 1: the fewest steps from any open cell in the leftmost column to any open
//! cell in the rightmost column.
//!
//! The map is far too large to build (19^10 cells per side). Instead, every block
//! (a room type expanded k times) is summed up by the distances between the four
//! doors in the middle of its sides. That is exact here because the doors away
//! from the middle of a block's side never lead to another door on its edge; the
//! code checks this at every level.
//! Part 2: there is no puzzle; the last star comes free with the other 23.

use std::cmp::Reverse;
use std::collections::{BinaryHeap, HashMap, HashSet, VecDeque};

const TOP: u8 = b'T';
const EXPANSIONS: usize = 8;
const INF: u64 = u64::MAX;

/// Doors, in the order N, E, S, W.
const N: usize = 0;
const E: usize = 1;
const S: usize = 2;
const W: usize = 3;
/// Leaving through door p: step (di, dj) into the neighbor, arriving at its door.
const STEP: [(isize, isize, usize); 4] = [(-1, 0, S), (0, 1, W), (1, 0, N), (0, -1, E)];

/// Steps between doors: `dist[p][q]`, `INF` if not connected.
type Distances = [[u64; 4]; 4];
/// A door of a sub-block in a block's template: (row, column, door).
type Node = (usize, usize, usize);

struct Room {
    template: Vec<Vec<u8>>,
    maze: Vec<Vec<u8>>,
}

fn parse(input: &str) -> Result<(usize, HashMap<u8, Room>), String> {
    let mut rooms = HashMap::new();
    for chunk in input.split("Room \"").skip(1) {
        let (name, body) = chunk.split_once("\":").ok_or("Expected 'Room \"X\":'")?;
        let &[name] = name.as_bytes() else {
            return Err(format!("Room name must be one character: {name:?}"));
        };
        let lines: Vec<&str> = body.split_whitespace().collect();
        let size = lines.first().map_or(0, |l| l.len());
        if lines.len() != 2 * size || lines.iter().any(|l| l.len() != size) {
            return Err(format!(
                "Room {:?}: expected a {size}x{size} template and maze",
                name as char
            ));
        }
        let grid = |ls: &[&str]| ls.iter().map(|l| l.as_bytes().to_vec()).collect();
        let room = Room {
            template: grid(&lines[..size]),
            maze: grid(&lines[size..]),
        };
        rooms.insert(name, room);
    }
    let n = rooms
        .get(&TOP)
        .ok_or(format!("No room {:?} in input", TOP as char))?
        .template
        .len();
    for (&name, room) in &rooms {
        let name = name as char;
        if room.template.len() != n || n % 2 == 0 {
            return Err(format!(
                "Room {name:?}: all rooms must be the same odd size"
            ));
        }
        if let Some(&c) = room
            .template
            .iter()
            .flatten()
            .find(|c| !rooms.contains_key(c))
        {
            return Err(format!("Room {name:?} uses unknown room {:?}", c as char));
        }
        if room.maze.iter().flatten().any(|&c| c != b'#' && c != b'.') {
            return Err(format!("Room {name:?}: maze may only contain '#' and '.'"));
        }
        let doors: HashSet<(usize, usize)> = door_cells(n).into_iter().collect();
        for r in 0..n {
            for c in 0..n {
                let on_edge = r == 0 || r == n - 1 || c == 0 || c == n - 1;
                if on_edge && (room.maze[r][c] == b'.') != doors.contains(&(r, c)) {
                    return Err(format!(
                        "Room {name:?}: the edge must be wall except one door per side"
                    ));
                }
            }
        }
    }
    Ok((n, rooms))
}

fn door_cells(n: usize) -> [(usize, usize); 4] {
    let m = n / 2;
    [(0, m), (m, n - 1), (n - 1, m), (m, 0)]
}

/// Steps between the room's four doors inside its maze (BFS).
fn room_distances(maze: &[Vec<u8>]) -> Distances {
    let n = maze.len();
    let cells = door_cells(n);
    let mut result = [[INF; 4]; 4];
    for (p, &start) in cells.iter().enumerate() {
        let mut dist = vec![vec![INF; n]; n];
        dist[start.0][start.1] = 0;
        let mut queue = VecDeque::from([start]);
        while let Some((r, c)) = queue.pop_front() {
            for (dr, dc, _) in STEP {
                let (a, b) = (r.wrapping_add_signed(dr), c.wrapping_add_signed(dc));
                if a < n && b < n && maze[a][b] == b'.' && dist[a][b] == INF {
                    dist[a][b] = dist[r][c] + 1;
                    queue.push_back((a, b));
                }
            }
        }
        for (q, &(r, c)) in cells.iter().enumerate() {
            result[p][q] = dist[r][c];
        }
    }
    result
}

/// Dijkstra over a block's door graph from several start doors. Returns the
/// distance to every door (`INF` = unreachable), indexed `[i][j][door]`.
fn shortest(
    template: &[Vec<u8>],
    dist: &HashMap<u8, Distances>,
    sources: &[Node],
) -> Vec<Vec<[u64; 4]>> {
    let n = template.len();
    let mut best = vec![vec![[INF; 4]; n]; n];
    let mut queue: BinaryHeap<Reverse<(u64, Node)>> =
        sources.iter().map(|&node| Reverse((0, node))).collect();
    while let Some(Reverse((d, (i, j, p)))) = queue.pop() {
        if best[i][j][p] != INF {
            continue;
        }
        best[i][j][p] = d;
        let inside = &dist[&template[i][j]];
        for q in 0..4 {
            if q != p && inside[p][q] != INF && best[i][j][q] == INF {
                queue.push(Reverse((d + inside[p][q], (i, j, q))));
            }
        }
        let (di, dj, q) = STEP[p];
        let (a, b) = (i.wrapping_add_signed(di), j.wrapping_add_signed(dj));
        if a < n && b < n && best[a][b][q] == INF {
            queue.push(Reverse((d + 1, (a, b, q))));
        }
    }
    best
}

/// The sub-block door in the middle of the block's side `door`.
fn middle(n: usize, door: usize) -> Node {
    let m = n / 2;
    [(0, m, N), (m, n - 1, E), (n - 1, m, S), (m, 0, W)][door]
}

/// Every sub-block door on the outside of the block.
fn edge_doors(n: usize) -> Vec<Node> {
    (0..n)
        .flat_map(|k| [(0, k, N), (k, n - 1, E), (n - 1, k, S), (k, 0, W)])
        .collect()
}

/// Fail unless only the middle doors of the block's sides are useful.
///
/// A door on the block's edge is useful if it connects, inside the block, to
/// another door on the edge. If at every level only middle doors are useful,
/// paths only ever cross between blocks at middle doors, and the middle-door
/// distances are exact.
fn check_middle_doors(
    template: &[Vec<u8>],
    dist: &HashMap<u8, Distances>,
    name: u8,
    level: usize,
) -> Result<(), String> {
    let n = template.len();
    let edge = edge_doors(n);
    for &door in &edge {
        if door == middle(n, door.2) {
            continue;
        }
        let reach = shortest(template, dist, &[door]);
        let others = edge
            .iter()
            .filter(|&&(i, j, p)| (i, j, p) != door && reach[i][j][p] != INF)
            .count();
        if others > 0 {
            return Err(format!(
                "Room {:?} at level {level}: door {door:?} away from the middle connects \
                 to another edge door; the middle-door shortcut isn't exact",
                name as char
            ));
        }
    }
    Ok(())
}

fn fewest_steps(n: usize, rooms: &HashMap<u8, Room>, expansions: usize) -> Result<u64, String> {
    // Level 0: every room is one maze.
    let mut dist: HashMap<u8, Distances> = rooms
        .iter()
        .map(|(&name, room)| (name, room_distances(&room.maze)))
        .collect();
    // Level k: a block is its template filled with level k-1 blocks.
    for level in 1..=expansions {
        let mut next = HashMap::new();
        for (&name, room) in rooms {
            check_middle_doors(&room.template, &dist, name, level)?;
            let mut d = [[INF; 4]; 4];
            for (p, row) in d.iter_mut().enumerate() {
                let best = shortest(&room.template, &dist, &[middle(n, p)]);
                for (q, cell) in row.iter_mut().enumerate() {
                    let (i, j, door) = middle(n, q);
                    *cell = best[i][j][door];
                }
            }
            next.insert(name, d);
        }
        dist = next;
    }
    // The workshop: the top template filled with fully expanded blocks. Start at
    // the left door of any left-column block, end at any right-column block.
    let starts: Vec<Node> = (0..n).map(|i| (i, 0, W)).collect();
    let best = shortest(&rooms[&TOP].template, &dist, &starts);
    match (0..n).map(|i| best[i][n - 1][E]).min() {
        Some(steps) if steps != INF => Ok(steps),
        _ => Err("No path from the leftmost to the rightmost column".to_string()),
    }
}

pub fn part1(input: &str) -> Result<Option<u64>, String> {
    let (n, rooms) = parse(input)?;
    Ok(Some(fewest_steps(n, &rooms, EXPANSIONS)?))
}

pub fn part2(_input: &str) -> Result<Option<&'static str>, String> {
    Ok(Some("no puzzle: the last star is free"))
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE: &str = include_str!("example.txt");

    #[test]
    fn example_room_distances() {
        let (_, rooms) = parse(EXAMPLE).unwrap();
        // Room T: W to E is 6 steps (around the wall in the middle).
        assert_eq!(room_distances(&rooms[&b'T'].maze)[W][E], 6);
        // Room 9: every door is a dead end.
        let nine = room_distances(&rooms[&b'9'].maze);
        assert!((0..4).all(|p| (0..4).all(|q| p == q || nine[p][q] == INF)));
    }

    #[test]
    fn example_without_expansion() {
        let (n, rooms) = parse(EXAMPLE).unwrap();
        assert_eq!(fewest_steps(n, &rooms, 0), Ok(40));
    }

    #[test]
    fn shortcut_check_rejects_open_rooms() {
        // An open 3x3 room: after one expansion, the corner rooms' doors on the
        // block's edge connect to other edge doors, so the shortcut isn't exact.
        let open = "Room \"T\":\n\nTTT\nTTT\nTTT\n\n#.#\n...\n#.#\n";
        let (n, rooms) = parse(open).unwrap();
        assert_eq!(fewest_steps(n, &rooms, 0), Ok(8));
        assert!(fewest_steps(n, &rooms, 1).is_err());
    }

    #[test]
    fn example_part1() {
        assert_eq!(part1(EXAMPLE), Ok(Some(19472200)));
    }
}
