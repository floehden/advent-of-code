//! Advent of Code 2026 runner (Rust).
//!
//! Each day lives in its own folder (01, 02, ...) containing a `solution.rs`
//! with `part1(input: &str)` and `part2(input: &str)`. Register new days in
//! `solvers()` below.
//!
//! Usage (from the 2026 folder):
//!     cargo run --release -- 1
//!     cargo run --release -- 1 -i 01/input.txt -o results/day01.txt -p 1

use clap::Parser;
use std::fmt::Display;
use std::fs;
use std::path::{Path, PathBuf};
use std::process::ExitCode;
use std::time::Instant;

#[path = "01/solution.rs"]
mod day01;
#[path = "02/solution.rs"]
mod day02;
#[path = "03/solution.rs"]
mod day03;
#[path = "04/solution.rs"]
mod day04;
#[path = "05/solution.rs"]
mod day05;
#[path = "06/solution.rs"]
mod day06;
#[path = "07/solution.rs"]
mod day07;
#[path = "08/solution.rs"]
mod day08;
#[path = "09/solution.rs"]
mod day09;
#[path = "10/solution.rs"]
mod day10;
#[path = "11/solution.rs"]
mod day11;
#[path = "12/solution.rs"]
mod day12;

/// A solver takes the raw input and returns the answer (`None` = not solved yet).
type Solver = fn(&str) -> Result<Option<String>, String>;

/// Turns a day's `fn(&str) -> Result<Option<T>, String>` into a `Solver`.
macro_rules! solver {
    ($f:path) => {
        |input: &str| -> Result<Option<String>, String> {
            $f(input).map(|answer| answer.map(|v| v.to_string()))
        }
    };
}

fn solvers(day: u32) -> Option<[Solver; 2]> {
    match day {
        1 => Some([solver!(day01::part1), solver!(day01::part2)]),
        2 => Some([solver!(day02::part1), solver!(day02::part2)]),
        3 => Some([solver!(day03::part1), solver!(day03::part2)]),
        4 => Some([solver!(day04::part1), solver!(day04::part2)]),
        5 => Some([solver!(day05::part1), solver!(day05::part2)]),
        6 => Some([solver!(day06::part1), solver!(day06::part2)]),
        7 => Some([solver!(day07::part1), solver!(day07::part2)]),
        8 => Some([solver!(day08::part1), solver!(day08::part2)]),
        9 => Some([solver!(day09::part1), solver!(day09::part2)]),
        10 => Some([solver!(day10::part1), solver!(day10::part2)]),
        11 => Some([solver!(day11::part1), solver!(day11::part2)]),
        12 => Some([solver!(day12::part1), solver!(day12::part2)]),
        _ => None,
    }
}

#[derive(Parser)]
#[command(about = "Run an Advent of Code 2026 solution.")]
struct Args {
    /// Day number (1-25)
    day: u32,
    /// Path to the puzzle input (default: <day>/input.txt)
    #[arg(short, long)]
    input: Option<PathBuf>,
    /// File to write the results to (default: print only)
    #[arg(short, long)]
    output: Option<PathBuf>,
    /// Run only this part (default: both)
    #[arg(short, long, value_parser = clap::value_parser!(u8).range(1..=2))]
    part: Option<u8>,
}

fn run(args: Args) -> Result<(), String> {
    let root = Path::new(env!("CARGO_MANIFEST_DIR"));
    let day_dir = root.join(format!("{:02}", args.day));
    let parts = solvers(args.day).ok_or(format!("No solution found for day {}", args.day))?;

    let input_path = args.input.unwrap_or_else(|| day_dir.join("input.txt"));
    let text = fs::read_to_string(&input_path)
        .map_err(|e| format!("Input file not found: {} ({e})", input_path.display()))?;
    let text = text.strip_prefix('\u{feff}').unwrap_or(&text);

    let selected: Vec<u8> = args.part.map_or(vec![1, 2], |p| vec![p]);
    let mut lines = vec![format!("Day {:02}", args.day)];
    for part in selected {
        let start = Instant::now();
        let result = parts[usize::from(part - 1)](text)?;
        let elapsed = start.elapsed().as_secs_f64() * 1000.0;
        let shown: &dyn Display = match &result {
            Some(answer) => answer,
            None => &"not solved",
        };
        lines.push(format!("Part {part}: {shown}  ({elapsed:.2} ms)"));
    }

    let output = lines.join("\n");
    println!("{output}");
    if let Some(path) = args.output {
        if let Some(parent) = path.parent().filter(|p| !p.as_os_str().is_empty()) {
            fs::create_dir_all(parent).map_err(|e| e.to_string())?;
        }
        fs::write(&path, output + "\n").map_err(|e| e.to_string())?;
        let shown = fs::canonicalize(&path).unwrap_or(path);
        println!("Results written to {}", shown.display());
    }
    Ok(())
}

fn main() -> ExitCode {
    match run(Args::parse()) {
        Ok(()) => ExitCode::SUCCESS,
        Err(e) => {
            eprintln!("Error: {e}");
            ExitCode::FAILURE
        }
    }
}
