use std::env;
use std::sync::{Arc, Barrier, Mutex};
use std::thread;
use std::time::Instant;

mod stats;
use stats::{print_stats, TimeTable};

// The lock repair: Mutex<T> owns the balance, so the only way to reach it is to
// take the lock. Forgetting the lock is a compile error, not a race.
const AMOUNT_OF_THREADS: u64 = 100;
const AMOUNT_OF_MONEY: u64 = 1;

fn main() {
    // The number of runs is the first command-line argument (mise passes --runs).
    let args: Vec<String> = env::args().collect();
    let amount_of_runs: u64 = args[1].parse().expect("Expected whole number");
    // The start gate: no thread deposits until all of them have reached it.
    // Arc lets every thread own a handle to the same barrier. A Rust Barrier
    // resets itself when it opens, so the one barrier is reused in every run.
    let barrier = Arc::new(Barrier::new(AMOUNT_OF_THREADS as usize));
    // The time and the final balance of every run, for print_stats.
    let mut timetable = TimeTable {
        elapsed_times: Vec::new(),
        balances: Vec::new(),
    };

    for _j in 0..amount_of_runs {
        // The balance inside a Mutex, inside an Arc: Arc (atomically reference
        // counted) lets all 100 threads own the same Mutex, and the Mutex lets
        // only one of them at a time reach the balance.
        let money = Arc::new(Mutex::new(0));
        let mut threads = Vec::new();
        let now = Instant::now();

        for _i in 0..AMOUNT_OF_THREADS {
            let money = Arc::clone(&money);
            let barrier = Arc::clone(&barrier);
            threads.push(thread::spawn(move || {
                barrier.wait(); // the start gate: every thread deposits at once
                // lock() waits until no other thread holds the lock, and returns
                // a guard that gives access to the balance. unwrap() stops the
                // thread if another thread panicked while holding the lock.
                let mut money = money.lock().unwrap();
                *money += AMOUNT_OF_MONEY;
                // The guard is dropped at the end of the closure, which unlocks
                // the Mutex. The unlock happens-before the next thread's lock,
                // so that thread sees this deposit.
            }));
        }

        // Wait for every thread to finish (like wg.Wait() in Go), so that all
        // deposits are done before the balance is read.
        for thread in threads {
            thread.join().unwrap();
        }

        let elapsed_time = now.elapsed();

        timetable.elapsed_times.push(elapsed_time);
        // Every thread is done, but the balance is still behind the lock.
        timetable.balances.push(*money.lock().unwrap());
    }

    print_stats("mutex", &timetable, AMOUNT_OF_THREADS, AMOUNT_OF_MONEY);
}
