//! Day 09: Peaceful Parlor.
//!
//! Every non-obstruction tile is a trace with exactly two connections. Each side
//! shared by two neighbouring traces is a connection that is unknown, yes or no
//! (sides at the border or next to an obstruction are always no). Known traces fix
//! their sides, and then these rules are applied until nothing changes:
//!
//! * a trace with two "yes" sides has "no" on the other sides;
//! * a trace whose "yes" plus unknown sides are exactly two has "yes" on all of them;
//! * part 2 only: a side must not close a loop unless that loop holds every trace.
//!
//! Part 1 counts the tiles whose four sides end up known. Part 2 needs every side
//! known, forming one closed loop.

// Directions: up, right, down, left.
const DR: [usize; 4] = [usize::MAX, 0, 1, 0]; // wrapping -1
const DC: [usize; 4] = [0, 1, 0, usize::MAX];

/// Shape, connected directions, base print time.
const SHAPES: [(u8, [usize; 2], u64); 6] = [
    (b'|', [0, 2], 2),
    (b'-', [1, 3], 3),
    (b'F', [1, 2], 5),
    (b'7', [2, 3], 7),
    (b'L', [0, 1], 11),
    (b'J', [0, 3], 13),
];

fn connections(tile: u8) -> Option<[usize; 2]> {
    SHAPES.iter().find(|s| s.0 == tile).map(|s| s.1)
}

#[derive(Clone, Copy, PartialEq)]
enum Side {
    Unknown,
    Yes,
    No,
}

fn parse(input: &str) -> Result<Vec<Vec<u8>>, String> {
    let grid: Vec<Vec<u8>> = input
        .lines()
        .map(str::trim)
        .filter(|l| !l.is_empty())
        .map(|l| l.as_bytes().to_vec())
        .collect();
    if grid.is_empty() || grid.iter().any(|row| row.len() != grid[0].len()) {
        return Err("Expected a non-empty rectangular grid".into());
    }
    for &t in grid.iter().flatten() {
        if t != b'#' && t != b'.' && connections(t).is_none() {
            return Err(format!("Unknown tile: {}", t as char));
        }
    }
    Ok(grid)
}

/// Sides between neighbouring traces, and the rules that decide them.
struct Board<'a> {
    grid: &'a [Vec<u8>],
    w: usize,
    single_loop: bool,
    /// Tiles are numbered r*w + c. sides[i][d] is the side id of tile i in
    /// direction d, or None at the border / next to an obstruction.
    sides: Vec<[Option<usize>; 4]>,
    /// Side id -> its two tiles.
    ends: Vec<(usize, usize)>,
    value: Vec<Side>,
    traces: Vec<usize>,
    yes: Vec<usize>,
    unknown: Vec<usize>,
    /// Paths of "yes" sides: for a path end, the far end and the number of tiles.
    other_end: Vec<usize>,
    length: Vec<usize>,
    closed: bool,
    queue: Vec<usize>,
}

impl<'a> Board<'a> {
    fn new(grid: &'a [Vec<u8>], single_loop: bool) -> Self {
        let (h, w) = (grid.len(), grid[0].len());
        let mut sides = vec![[None; 4]; h * w];
        let mut ends = Vec::new();
        for r in 0..h {
            for c in 0..w {
                for d in [1, 2] {
                    // right and down, so each side is created once
                    let (nr, nc) = (r.wrapping_add(DR[d]), c.wrapping_add(DC[d]));
                    if nr < h && nc < w && grid[r][c] != b'#' && grid[nr][nc] != b'#' {
                        let (a, b) = (r * w + c, nr * w + nc);
                        sides[a][d] = Some(ends.len());
                        sides[b][(d + 2) % 4] = Some(ends.len());
                        ends.push((a, b));
                    }
                }
            }
        }
        let traces: Vec<usize> = (0..h * w).filter(|&i| grid[i / w][i % w] != b'#').collect();
        let unknown = sides.iter().map(|s| s.iter().flatten().count()).collect();
        Board {
            grid,
            w,
            single_loop,
            value: vec![Side::Unknown; ends.len()],
            sides,
            ends,
            queue: traces.clone(),
            traces,
            yes: vec![0; h * w],
            unknown,
            other_end: (0..h * w).collect(),
            length: vec![1; h * w],
            closed: false,
        }
    }

    fn at(&self, i: usize) -> String {
        format!("row {}, column {}", i / self.w + 1, i % self.w + 1)
    }

    fn set_side(&mut self, s: usize, value: Side) -> Result<(), String> {
        if self.value[s] != Side::Unknown {
            if self.value[s] != value {
                return Err(format!("Contradiction at {}", self.at(self.ends[s].0)));
            }
            return Ok(());
        }
        let (a, b) = self.ends[s];
        self.value[s] = value;
        self.unknown[a] -= 1;
        self.unknown[b] -= 1;
        self.queue.extend([a, b]);
        if value == Side::Yes {
            self.yes[a] += 1;
            self.yes[b] += 1;
            if self.single_loop {
                self.join(a, b)?;
            }
        }
        Ok(())
    }

    /// Track paths for part 2: a and b were just connected.
    fn join(&mut self, a: usize, b: usize) -> Result<(), String> {
        let (ea, eb) = (self.other_end[a], self.other_end[b]);
        if ea == b {
            // a and b are the two ends of one path: it closes a loop
            if self.length[a] != self.traces.len() {
                return Err(format!("Loop without all traces closes at {}", self.at(a)));
            }
            self.closed = true;
            return Ok(());
        }
        let length = self.length[ea] + self.length[eb];
        self.other_end[ea] = eb;
        self.other_end[eb] = ea;
        self.length[ea] = length;
        self.length[eb] = length;
        if length < self.traces.len() {
            // The new path's two ends must not be joined directly. (For a path of
            // two tiles, the side between them is the one just set to yes.)
            for s in self.sides[ea].into_iter().flatten() {
                let (x, y) = self.ends[s];
                if self.value[s] == Side::Unknown && (x == eb || y == eb) {
                    self.set_side(s, Side::No)?;
                }
            }
        }
        Ok(())
    }

    fn propagate(&mut self) -> Result<(), String> {
        while let Some(i) = self.queue.pop() {
            let (yes, unknown) = (self.yes[i], self.unknown[i]);
            if yes > 2 || yes + unknown < 2 {
                return Err(format!("No valid shape at {}", self.at(i)));
            }
            if unknown > 0 && (yes == 2 || yes + unknown == 2) {
                let value = if yes == 2 { Side::No } else { Side::Yes };
                for s in self.sides[i].into_iter().flatten() {
                    if self.value[s] == Side::Unknown {
                        self.set_side(s, value)?;
                    }
                }
            }
        }
        Ok(())
    }

    /// Apply the known traces and the rules; return the grid with deduced shapes.
    fn solve(&mut self) -> Result<Vec<Vec<u8>>, String> {
        for idx in 0..self.traces.len() {
            let i = self.traces[idx];
            let Some(dirs) = connections(self.grid[i / self.w][i % self.w]) else { continue };
            for d in 0..4 {
                match self.sides[i][d] {
                    Some(s) => {
                        let value = if dirs.contains(&d) { Side::Yes } else { Side::No };
                        self.set_side(s, value)?;
                    }
                    None if dirs.contains(&d) => {
                        return Err(format!("Trace at {} connects to nothing", self.at(i)));
                    }
                    None => {}
                }
            }
        }
        self.propagate()?;

        let mut result = self.grid.to_vec();
        for &i in &self.traces {
            let values = self.sides[i].map(|s| s.map_or(Side::No, |s| self.value[s]));
            if values.contains(&Side::Unknown) {
                continue;
            }
            let dirs: Vec<usize> = (0..4).filter(|&d| values[d] == Side::Yes).collect();
            result[i / self.w][i % self.w] = SHAPES.iter().find(|s| s.1[..] == dirs[..]).unwrap().0;
        }
        Ok(result)
    }
}

fn print_time(grid: &[Vec<u8>]) -> u64 {
    let mut total = 0;
    for (r, row) in grid.iter().enumerate() {
        for (c, &tile) in row.iter().enumerate() {
            if let Some(s) = SHAPES.iter().find(|s| s.0 == tile) {
                total += s.2 * (1 + r as u64 + 1000 * c as u64);
            }
        }
    }
    total
}

fn deduce(grid: &[Vec<u8>]) -> Result<Vec<Vec<u8>>, String> {
    Board::new(grid, false).solve()
}

fn repair(grid: &[Vec<u8>]) -> Result<Vec<Vec<u8>>, String> {
    let mut board = Board::new(grid, true);
    let result = board.solve()?;
    let undecided = board.value.iter().filter(|&&v| v == Side::Unknown).count();
    if undecided > 0 || !board.closed {
        return Err(format!("The rules leave {undecided} sides undecided; no single loop found"));
    }
    Ok(result)
}

pub fn part1(input: &str) -> Result<Option<u64>, String> {
    Ok(Some(print_time(&deduce(&parse(input)?)?)))
}

pub fn part2(input: &str) -> Result<Option<u64>, String> {
    Ok(Some(print_time(&repair(&parse(input)?)?)))
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE1: &str = "...#..\n......\nF...F.\nL..7..\n......\n...#..\n";
    const EXAMPLE3: &str = "..........\n.|.F..|...\n..|....-..\n...L.F-..J\nL...#...-.\n\
                            .....-...|\n..7#L..|..\n|.........\n..||..-.-.\n..........\n";

    fn show(grid: Vec<Vec<u8>>) -> String {
        grid.into_iter().map(|r| String::from_utf8(r).unwrap()).collect::<Vec<_>>().join("\n")
    }

    #[test]
    fn example1() {
        let grid = parse(EXAMPLE1).unwrap();
        assert_eq!(show(deduce(&grid).unwrap()), "F-7#F7\nL.....\nF..JF.\nL..7..\nF.....\nL-J#LJ");
        assert_eq!(show(repair(&grid).unwrap()), "F-7#F7\nL7|FJ|\nFJLJFJ\nL7F7L7\nFJ|L7|\nL-J#LJ");
        assert_eq!(part1(EXAMPLE1), Ok(Some(290521)));
        assert_eq!(part2(EXAMPLE1), Ok(Some(662985)));
    }

    #[test]
    fn example2() {
        assert_eq!(part1("F-7\n|#|\nL-J\n"), Ok(Some(50104)));
    }

    #[test]
    fn example3() {
        let grid = parse(EXAMPLE3).unwrap();
        assert_eq!(
            show(deduce(&grid).unwrap()),
            "F7F-.....7\n|||F..|L..\n..||FJL-..\n...LJF-..J\nL..7#L..-7\n\
             F..JF-.F7|\n|F7#L..|||\n|||F...JLJ\n||||..---7\nLJLJL----J"
        );
        assert_eq!(
            show(repair(&grid).unwrap()),
            "F7F-7F7F-7\n|||FJ||L7|\n||||FJL-J|\n|LJLJF---J\nL--7#L---7\n\
             F--JF-7F7|\n|F7#L7||||\n|||F7|LJLJ\n|||||L---7\nLJLJL----J"
        );
        assert_eq!(part1(EXAMPLE3), Ok(Some(1853455)));
        assert_eq!(part2(EXAMPLE3), Ok(Some(2663193)));
    }

    #[test]
    fn two_separate_loops_are_rejected() {
        assert!(part2("F7F7\nLJLJ\n").is_err());
    }
}
