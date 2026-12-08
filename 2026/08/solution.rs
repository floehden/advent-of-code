//! Day 08: Word Pass.
//!
//! Step N appends the N letters starting at the N-th letter, reversed. Instead of
//! building the string, every password letter is traced back to the letter it was
//! copied from until it lands in the seed, which also works for part 2's start of
//! about 10^14.

/// Seed, 1-based password start, password length.
fn parse(input: &str) -> Result<(String, usize, usize), String> {
    let mut seed = None;
    let mut start = None;
    let mut length = None;
    for line in input.lines() {
        let Some((key, value)) = line.split_once(':') else { continue };
        let value = value.trim();
        match key.trim() {
            "Seed" => seed = Some(value.to_string()),
            "Password start" => start = value.parse().ok(),
            "Password length" => length = value.parse().ok(),
            _ => {}
        }
    }
    match (seed, start, length) {
        (Some(s), Some(st), Some(l)) => Ok((s, st, l)),
        _ => Err("Expected 'Seed:', 'Password start:' and 'Password length:' lines".into()),
    }
}

/// Run the extension steps literally (used in tests to cross-check `letter_at`).
#[cfg_attr(not(test), allow(dead_code))]
fn extend(seed: &str, min_length: usize) -> Result<Vec<u8>, String> {
    let mut letters = seed.as_bytes().to_vec();
    let mut step = 0;
    while letters.len() < min_length {
        step += 1;
        // 1-based: the `step` letters starting at letter `step` are the
        // 0-based indices step-1 .. 2*step-2.
        if 2 * step - 1 > letters.len() {
            return Err(format!("Seed too short: step {step} needs {} letters", 2 * step - 1));
        }
        let copied: Vec<u8> = letters[step - 1..2 * step - 1].iter().rev().copied().collect();
        letters.extend(copied);
    }
    Ok(letters)
}

const PART2_OFFSET: u64 = 100_000_000_000_000;

/// For a 0-based position past the seed: (step that wrote it, offset within that step).
/// Before step N the string has `seed_len + (N-1)N/2` letters.
fn step_of(seed_len: u64, pos: u64) -> (u64, u64) {
    let x = pos - seed_len;
    let m = ((8 * x + 1).isqrt() - 1) / 2; // largest m with m(m+1)/2 <= x
    (m + 1, x - m * (m + 1) / 2)
}

/// Every step up to the one writing `last_pos` must find enough letters. Step s
/// needs 2s-1 letters and has seed_len + s(s-1)/2; the margin grows from step 3
/// on, so checking steps 1..3 is enough.
fn check_seed(seed_len: u64, last_pos: u64) -> Result<(), String> {
    if last_pos < seed_len {
        return Ok(());
    }
    let (last_step, _) = step_of(seed_len, last_pos);
    for s in 1..=last_step.min(3) {
        if 2 * s - 1 > seed_len + s * (s - 1) / 2 {
            return Err(format!("Seed too short: step {s} needs {} letters", 2 * s - 1));
        }
    }
    Ok(())
}

/// Letter at 0-based `pos` of the (conceptually) extended string.
fn letter_at(seed: &[u8], mut pos: u64) -> u8 {
    let seed_len = seed.len() as u64;
    while pos >= seed_len {
        let (step, k) = step_of(seed_len, pos);
        pos = 2 * step - 2 - k; // step copies indices step-1 .. 2*step-2 reversed
    }
    seed[pos as usize]
}

fn password(seed: &str, start: u64, length: u64) -> Result<String, String> {
    if start == 0 || length == 0 {
        return Err("Password start and length must be at least 1".into());
    }
    let seed = seed.as_bytes();
    check_seed(seed.len() as u64, start + length - 2)?;
    let letters: Vec<u8> = (0..length).map(|i| letter_at(seed, start - 1 + i)).collect();
    Ok(String::from_utf8_lossy(&letters).into_owned())
}

pub fn part1(input: &str) -> Result<Option<String>, String> {
    let (seed, start, length) = parse(input)?;
    password(&seed, start as u64, length as u64).map(Some)
}

pub fn part2(input: &str) -> Result<Option<String>, String> {
    let (seed, start, length) = parse(input)?;
    password(&seed, start as u64 + PART2_OFFSET, length as u64).map(Some)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn example_steps() {
        // After 11 steps, the example string from the task.
        let letters = extend("abcde", 71).unwrap();
        assert_eq!(
            String::from_utf8(letters).unwrap(),
            "abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc"
        );
    }

    #[test]
    fn example_part1() {
        let input = "Seed: abcde\nPassword start: 60\nPassword length: 8";
        assert_eq!(part1(input), Ok(Some("dceacbed".to_string())));
    }

    #[test]
    fn letter_at_matches_extend() {
        for seed in ["abcde", "ab", "kpscdgjf"] {
            let full = extend(seed, 5000).unwrap();
            for (p, &c) in full.iter().enumerate() {
                assert_eq!(letter_at(seed.as_bytes(), p as u64), c, "{seed} @ {p}");
            }
        }
    }

    #[test]
    fn example_part2() {
        let input = "Seed: abcde\nPassword start: 60\nPassword length: 8";
        assert_eq!(part2(input), Ok(Some("edebcaac".to_string())));
    }
}
