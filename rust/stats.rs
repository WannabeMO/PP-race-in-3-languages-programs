// What every runnable Rust variant measures and prints, shared with `mod stats;`.
// The labels are the same as in the Go and Java programs.
use std::time::Duration;

// One entry per run: how long it took and the balance it ended with.
pub struct TimeTable {
    pub elapsed_times: Vec<Duration>,
    pub balances: Vec<u64>,
}

// Prints what was lost over all runs, with the same lines as the Go and Java
// programs: each run should end with threads * money.
pub fn print_stats(variant: &str, timetable: &TimeTable, threads: u64, money: u64) {
    let runs = timetable.balances.len() as u64;
    let expected = threads * money;
    // Deposits lost in each run: the missing kr. divided by the kr. per deposit.
    let lost: Vec<u64> = timetable.balances.iter().map(|m| (expected - m) / money).collect();
    let total_lost: u64 = lost.iter().sum();
    let runs_with_loss = lost.iter().filter(|l| **l > 0).count() as u64;
    let most_lost = lost.iter().max().copied().unwrap_or(0);
    let deposits = runs * threads;
    let total: Duration = timetable.elapsed_times.iter().sum();
    let total_ms = total.as_secs_f64() * 1000.0;

    println!("{:<15} {}", "variant", variant);
    println!("{:<15} {}", "runs", runs);
    println!("{:<15} {} per run", "threads", threads);
    println!("{:<15} {} kr. each", "deposit", money);
    println!("{:<15} {} kr. per run", "expected", expected);
    if runs == 1 {
        // Over many runs the balance differs from run to run, so it is only
        // shown for a single run.
        println!("{:<15} {} kr.", "balance", timetable.balances[0]);
    }
    println!("{:<15} {} of {} deposits ({:.2}%)", "lost", total_lost, deposits, 100.0 * total_lost as f64 / deposits as f64);
    println!("{:<15} {} of {} ({:.1}%)", "runs with loss", runs_with_loss, runs, 100.0 * runs_with_loss as f64 / runs as f64);
    println!("{:<15} {} in one run", "most lost", most_lost);
    println!("{:<15} {:.3} ms per run on average, {:.3} ms in total", "time", total_ms / runs as f64, total_ms);
}
