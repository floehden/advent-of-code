//! Day 02: Fulminating Farmland.
//!
//! Part 1: total distance a robot travels along the repeating waypoint
//! pattern "roygbv", always moving to the next waypoint of the given color.
//! Part 2: rearrange the program greedily so every move is as long as possible.

const COLORS: &[u8; 6] = b"roygbv";
const N: usize = COLORS.len();

/// Converts the program into color indices (r=0, o=1, ..., v=5).
fn parse(input: &str) -> Result<Vec<usize>, String> {
    input
        .split_whitespace()
        .flat_map(str::bytes)
        .map(|c| {
            let c = c.to_ascii_lowercase();
            COLORS
                .iter()
                .position(|&color| color == c)
                .ok_or(format!("Unknown color in program: {:?}", c as char))
        })
        .collect()
}

/// Distance from color index `position` to the next waypoint of color `target`.
///
/// Always between 1 and 6: the current waypoint itself does not count,
/// so going to the same color travels a full cycle of 6.
fn step(position: usize, target: usize) -> u64 {
    ((target + N - position - 1) % N + 1) as u64
}

pub fn part1(input: &str) -> Result<Option<u64>, String> {
    let mut position = 0; // starts on red
    let mut total = 0;
    for color in parse(input)? {
        total += step(position, color);
        position = color;
    }
    Ok(Some(total))
}

pub fn part2(input: &str) -> Result<Option<u64>, String> {
    let program = parse(input)?;
    let mut remaining = [0usize; N];
    for &color in &program {
        remaining[color] += 1;
    }

    let mut position = 0; // starts on red
    let mut total = 0;
    for _ in 0..program.len() {
        // back = 0 -> distance 6, back = 1 -> distance 5, ...
        let color = (0..N)
            .map(|back| (position + N - back) % N)
            .find(|&color| remaining[color] > 0)
            .expect("an instruction is left");
        remaining[color] -= 1;
        total += step(position, color);
        position = color;
    }
    Ok(Some(total))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn examples_part1() {
        for (program, expected) in [("obbvb", 16), ("roygbv", 11), ("vbgyor", 30), ("vvvvvv", 35)] {
            assert_eq!(part1(program), Ok(Some(expected)), "program {program}");
        }
    }

    #[test]
    fn examples_part2() {
        for (program, expected) in [
            ("rybryb", 32),
            ("vrvbvg", 33),
            ("groovyyoyo", 55),
            ("roygbvroygbvroygbv", 103),
        ] {
            assert_eq!(part2(program), Ok(Some(expected)), "program {program}");
        }
    }
}
