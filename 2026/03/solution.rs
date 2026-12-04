//! Day 03: Foggy Forest.
//!
//! Part 1: count the grid-aligned squares that have a tree (#) on all four corners.
//! Part 2: count such squares at any rotation.

fn parse(input: &str) -> Result<Vec<Vec<bool>>, String> {
    input
        .lines()
        .map(str::trim)
        .filter(|line| !line.is_empty())
        .map(|line| {
            line.chars()
                .map(|c| match c {
                    '#' => Ok(true),
                    '.' => Ok(false),
                    other => Err(format!("Unknown character in map: {other:?}")),
                })
                .collect()
        })
        .collect()
}

fn is_tree(grid: &[Vec<bool>], row: usize, col: usize) -> bool {
    grid.get(row).and_then(|line| line.get(col)).copied().unwrap_or(false)
}

pub fn part1(input: &str) -> Result<Option<u64>, String> {
    let grid = parse(input)?;
    let mut count = 0;
    for (r, line) in grid.iter().enumerate() {
        let trees: Vec<usize> = (0..line.len()).filter(|&c| line[c]).collect();
        // Every pair of trees in a row is the top edge of at most one square:
        // the one whose side equals their distance, extending downwards.
        for (i, &left) in trees.iter().enumerate() {
            for &right in &trees[i + 1..] {
                let side = right - left;
                if is_tree(&grid, r + side, left) && is_tree(&grid, r + side, right) {
                    count += 1;
                }
            }
        }
    }
    Ok(Some(count))
}

pub fn part2(input: &str) -> Result<Option<u64>, String> {
    let grid = parse(input)?;
    let trees: Vec<(i64, i64)> = grid
        .iter()
        .enumerate()
        .flat_map(|(r, line)| {
            line.iter()
                .enumerate()
                .filter(|&(_, &tree)| tree)
                .map(move |(c, _)| (r as i64, c as i64))
        })
        .collect();
    let at = |r: i64, c: i64| r >= 0 && c >= 0 && is_tree(&grid, r as usize, c as usize);

    let mut count = 0;
    for &(ar, ac) in &trees {
        for &(br, bc) in &trees {
            let (dr, dc) = (br - ar, bc - ac);
            // Walking around a square, its four edges are one vector rotated by
            // 90° each time. Exactly one of them points right and not up
            // (dc > 0, dr >= 0), so only that edge is used: every square once.
            if dc <= 0 || dr < 0 {
                continue;
            }
            // Rotate (dr, dc) by 90°: (dc, -dr). The other two corners are
            // b and a moved by that rotated vector.
            if at(br + dc, bc - dr) && at(ar + dc, ac - dr) {
                count += 1;
            }
        }
    }
    Ok(Some(count))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn examples_part1() {
        let examples = [
            ("#...#\n.....\n.....\n.....\n#...#", 1),
            ("#..#\n.##.\n.##.\n#..#", 2),
            ("#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#", 2),
            ("#.#.#\n.....\n#.#.#\n.....\n#.#.#", 5),
            ("#####\n#####\n#####\n#####\n#####", 30),
        ];
        for (map, expected) in examples {
            assert_eq!(part1(map), Ok(Some(expected)), "map:\n{map}");
        }
    }

    #[test]
    fn examples_part2() {
        let examples = [
            ("#...#\n.....\n.....\n.....\n#...#", 1),
            (".#...\n....#\n.....\n#....\n...#.", 1),
            ("#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#", 6),
            ("#.###\n.##.#\n##.##\n.#.#.\n.##.#", 5),
            (&"#######\n".repeat(7), 196),
        ];
        for (map, expected) in examples {
            assert_eq!(part2(map), Ok(Some(expected)), "map:\n{map}");
        }
    }
}
