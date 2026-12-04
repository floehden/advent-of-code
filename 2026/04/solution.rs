//! Day 04: Perilous Pier.
//!
//! Part 1: for each barcode, the fewest printer instructions (shortest repeating
//! pattern) that reproduce all readable colors; '?' may be any color.
//! Part 2: the same for all lines joined into one long barcode.

fn parse(input: &str) -> Result<Vec<Vec<u8>>, String> {
    input
        .lines()
        .map(str::trim)
        .filter(|line| !line.is_empty())
        .map(|line| {
            let barcode = line.to_ascii_lowercase().into_bytes();
            match barcode.iter().find(|c| !b"roygbv?".contains(c)) {
                Some(&c) => Err(format!("Unknown character in barcode: {:?}", c as char)),
                None => Ok(barcode),
            }
        })
        .collect()
}

/// True if repeating a pattern of length `period` can produce `barcode`.
///
/// Position i is printed by instruction i % period, so all readable colors
/// at positions with the same remainder must be equal.
fn fits(barcode: &[u8], period: usize) -> bool {
    let mut pattern: Vec<Option<u8>> = vec![None; period];
    for (i, &color) in barcode.iter().enumerate() {
        if color == b'?' {
            continue;
        }
        match pattern[i % period] {
            None => pattern[i % period] = Some(color),
            Some(existing) if existing != color => return false,
            Some(_) => {}
        }
    }
    true
}

fn min_instructions(barcode: &[u8]) -> usize {
    // period == barcode.len() always fits.
    (1..=barcode.len())
        .find(|&p| fits(barcode, p))
        .unwrap_or(barcode.len())
}

pub fn part1(input: &str) -> Result<Option<usize>, String> {
    Ok(Some(parse(input)?.iter().map(|b| min_instructions(b)).sum()))
}

pub fn part2(input: &str) -> Result<Option<usize>, String> {
    // The whole input is one barcode: join the lines and solve it like part 1.
    Ok(Some(min_instructions(&parse(input)?.concat())))
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE: &str = "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???";

    #[test]
    fn example_per_barcode() {
        let expected = [3, 2, 5, 4, 1, 1];
        for (barcode, want) in EXAMPLE.lines().zip(expected) {
            assert_eq!(min_instructions(barcode.as_bytes()), want, "barcode {barcode}");
        }
    }

    #[test]
    fn example_part1() {
        assert_eq!(part1(EXAMPLE), Ok(Some(16)));
    }

    #[test]
    fn example_part2() {
        let document = "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n\
                        ?y??v?or\n????r?o\n??\n?????\n?r??v?r";
        assert_eq!(part2(document), Ok(Some(16)));
    }
}
