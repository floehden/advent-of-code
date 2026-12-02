//! Day 01: Dusty Shed.
//!
//! Part 1: multiply together the three IDs that appear most often.
//! Part 2: multiply together the three IDs that appear least often.

use std::collections::HashMap;

fn parse(input: &str) -> Result<Vec<u64>, String> {
    input
        .split_whitespace()
        .map(|token| token.parse().map_err(|_| format!("Not a number: {token:?}")))
        .collect()
}

/// Multiply the `n` most (or least) frequent IDs.
///
/// Errors if the selection is ambiguous, i.e. the n-th and (n+1)-th IDs
/// in the frequency ranking appear equally often.
fn product_of_extremes(input: &str, most_common: bool, n: usize) -> Result<u64, String> {
    let mut counts: HashMap<u64, usize> = HashMap::new();
    for id in parse(input)? {
        *counts.entry(id).or_default() += 1;
    }
    let mut ranking: Vec<(u64, usize)> = counts.into_iter().collect();
    if most_common {
        ranking.sort_by(|a, b| b.1.cmp(&a.1));
    } else {
        ranking.sort_by(|a, b| a.1.cmp(&b.1));
    }

    if ranking.len() < n {
        return Err(format!("Input contains fewer than {n} distinct IDs."));
    }
    if ranking.len() > n && ranking[n - 1].1 == ranking[n].1 {
        let ((a, count), (b, _)) = (ranking[n - 1], ranking[n]);
        return Err(format!("Ambiguous: IDs {a} and {b} tie at position {n} ({count} occurrences)."));
    }
    Ok(ranking[..n].iter().map(|(id, _)| id).product())
}

pub fn part1(input: &str) -> Result<Option<u64>, String> {
    product_of_extremes(input, true, 3).map(Some)
}

pub fn part2(input: &str) -> Result<Option<u64>, String> {
    product_of_extremes(input, false, 3).map(Some)
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE: &str = "57 57 55 57 76 78 57 45 43 78 43 76 43 78 57 45 57 76 43 43 76";

    #[test]
    fn example_part1() {
        assert_eq!(part1(EXAMPLE), Ok(Some(186276)));
    }

    #[test]
    fn example_part2() {
        assert_eq!(part2(EXAMPLE), Ok(Some(193050)));
    }
}
