//! Day 05: Rhythmic Factory.
//!
//! Part 1: the sum of every distinct number a fancy microwave can display after
//! at most three button presses, starting from 0.
//! Part 2: the same for any number of presses, with a four-digit screen: a
//! button that would go above 9999 does nothing.

use std::collections::HashSet;

#[derive(Debug, Clone, PartialEq)]
enum Button {
    Append(String),
    Multiply(u64),
    Divide(u64),
    Replace(String, String),
    Octal,
    Backspace,
}

fn is_number(s: &str) -> bool {
    !s.is_empty() && s.bytes().all(|c| c.is_ascii_digit())
}

fn parse_number(s: &str) -> Result<u64, String> {
    s.parse().map_err(|_| format!("Number too large: {s}"))
}

fn parse_button(label: &str) -> Result<Button, String> {
    let label = label.trim();
    let unknown = || format!("Unknown button: [{label}]");
    if is_number(label) {
        return Ok(Button::Append(label.to_string()));
    }
    if let Some(n) = label.strip_prefix('*').filter(|n| is_number(n)) {
        return Ok(Button::Multiply(parse_number(n)?));
    }
    if let Some(n) = label.strip_prefix('/').filter(|n| is_number(n)) {
        return match parse_number(n)? {
            0 => Err("Button [/0] divides by zero".to_string()),
            divisor => Ok(Button::Divide(divisor)),
        };
    }
    if let Some((old, new)) = label.split_once("->") {
        if is_number(old) && is_number(new) {
            return Ok(Button::Replace(old.to_string(), new.to_string()));
        }
        return Err(unknown());
    }
    match label {
        "oct" => Ok(Button::Octal),
        "bksp" => Ok(Button::Backspace),
        _ => Err(unknown()),
    }
}

fn parse(input: &str) -> Result<Vec<Button>, String> {
    let mut buttons = Vec::new();
    let mut rest = input;
    while let Some(start) = rest.find('[') {
        let end = rest[start..].find(']').ok_or("Unclosed '[' in input")?;
        buttons.push(parse_button(&rest[start + 1..start + end])?);
        rest = &rest[start + end + 1..];
    }
    if buttons.is_empty() {
        return Err("No buttons found in input".to_string());
    }
    Ok(buttons)
}

/// The displayed value after pressing `button` while `value` is shown.
/// `None` if the result does not fit in a u64.
fn press(value: u64, button: &Button) -> Option<u64> {
    match button {
        Button::Append(digits) if value == 0 => digits.parse().ok(),
        Button::Append(digits) => format!("{value}{digits}").parse().ok(),
        Button::Multiply(factor) => value.checked_mul(*factor),
        Button::Divide(divisor) => Some(value / divisor),
        Button::Replace(old, new) => value.to_string().replace(old, new).parse().ok(),
        Button::Octal => format!("{value:o}").parse().ok(),
        Button::Backspace => Some(value / 10),
    }
}

/// Every value reachable from 0.
///
/// `presses`: at most this many button presses (`None` = any number).
/// `limit`: the largest value the screen can show; a button that would go
/// above it does nothing (`None` = no limit, and a u64 overflow is an error).
///
/// Breadth-first: each round presses every button on the values that were new
/// in the previous round, until the press limit or until nothing new appears.
/// A value seen earlier was reached with fewer presses, so its successors are
/// already covered.
fn reachable(
    buttons: &[Button],
    presses: Option<usize>,
    limit: Option<u64>,
) -> Result<HashSet<u64>, String> {
    let mut seen = HashSet::from([0]);
    let mut frontier = vec![0];
    let mut round = 0;
    while !frontier.is_empty() && presses.is_none_or(|p| round < p) {
        let mut next = Vec::new();
        for &value in &frontier {
            for button in buttons {
                let shown = match (press(value, button), limit) {
                    (Some(v), Some(max)) if v > max => continue, // button does nothing
                    (Some(v), _) => v,
                    (None, Some(_)) => continue, // above any u64 limit too
                    (None, None) => return Err("Displayed value got too large for u64".into()),
                };
                if seen.insert(shown) {
                    next.push(shown);
                }
            }
        }
        frontier = next;
        round += 1;
    }
    Ok(seen)
}

/// The screen shows at most four digits in part 2.
const SCREEN_MAX: u64 = 9999;

pub fn part1(input: &str) -> Result<Option<u64>, String> {
    Ok(Some(reachable(&parse(input)?, Some(3), None)?.iter().sum()))
}

pub fn part2(input: &str) -> Result<Option<u64>, String> {
    let seen = reachable(&parse(input)?, None, Some(SCREEN_MAX))?;
    Ok(Some(seen.iter().sum()))
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE: &str = "[9] [*9] [/2] [1->9] [oct] [bksp]";

    fn press_all(start: u64, labels: &[&str]) -> u64 {
        labels.iter().fold(start, |value, label| {
            press(value, &parse_button(label).unwrap()).unwrap()
        })
    }

    #[test]
    fn button_examples() {
        assert_eq!(press_all(0, &["3"]), 3);
        assert_eq!(press_all(0, &["3", "3"]), 33);
        assert_eq!(press_all(0, &["*11"]), 0);
        assert_eq!(press_all(123, &["*11"]), 1353);
        assert_eq!(press_all(118, &["/7"]), 16);
        assert_eq!(press_all(118, &["/7", "/7"]), 2);
        assert_eq!(press_all(101, &["1->8"]), 808);
        assert_eq!(press_all(0, &["0->8"]), 8);
        assert_eq!(press_all(123, &["oct"]), 173);
        assert_eq!(press_all(123, &["oct", "oct"]), 255);
        assert_eq!(press_all(26, &["bksp"]), 2);
        assert_eq!(press_all(26, &["bksp", "bksp", "bksp"]), 0);
    }

    #[test]
    fn example_reachable() {
        let mut numbers: Vec<u64> = reachable(&parse(EXAMPLE).unwrap(), Some(3), None)
            .unwrap()
            .into_iter()
            .collect();
        numbers.sort_unstable();
        let expected = [
            0, 1, 2, 4, 5, 8, 9, 11, 13, 36, 40, 49, 81, 89, 99, 119, 121, 143, 729, 819, 891, 999,
        ];
        assert_eq!(numbers, expected);
    }

    #[test]
    fn example_part1() {
        assert_eq!(part1(EXAMPLE), Ok(Some(4268)));
    }

    #[test]
    fn screen_limit() {
        // From the task: [*2] on 4096 gives 8192, on 8192 it does nothing.
        let buttons = parse("[4096] [*2]").unwrap();
        let seen = reachable(&buttons, None, Some(SCREEN_MAX)).unwrap();
        assert_eq!(seen, HashSet::from([0, 4096, 8192]));
    }

    #[test]
    fn example_part2() {
        assert_eq!(part2(EXAMPLE), Ok(Some(35332647)));
    }
}
