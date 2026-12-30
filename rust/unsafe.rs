use std::env;
use std::sync::{Arc, Barrier};
use std::thread::{self};
use std::time::Instant;

mod stats;
use stats::{print_stats, TimeTable};

// The loss left to chance: 100 threads deposit at once, with nothing between
// the read and the write. (barrier.rs forces the loss with 2 threads.)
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
        moneys: Vec::new(),
    };

    for _j in 0..amount_of_runs {
        // The balance. The borrow checker would refuse to let several threads
        // write it (see main.rs), so each thread gets its address as a plain
        // number instead: a raw pointer cannot be sent to another thread, a usize can.
        let mut money: u64 = 0;
        let addr = &mut money as *mut u64 as usize;
        let mut threads = Vec::new();
        let now = Instant::now();

        for _i in 0..AMOUNT_OF_THREADS {
            let barrier = Arc::clone(&barrier);
            threads.push(thread::spawn(move || {
                let ptr = addr as *mut u64;
                barrier.wait(); // the start gate: every thread deposits at once
                // The deposit: read the balance and write it back plus 1 kr.
                // Nothing orders one thread's write before another's read, so
                // this is a data race, which Rust calls undefined behaviour. It
                // compiles only because unsafe turns the compiler's checks off.
                unsafe { *ptr += AMOUNT_OF_MONEY }
            }));
        }

        // Wait for every thread to finish (like wg.Wait() in Go), so that all
        // deposits are done before the balance is read.
        for thread in threads {
            thread.join().unwrap();
        }

        let elapsed_time = now.elapsed();

        timetable.elapsed_times.push(elapsed_time);
        timetable.moneys.push(money);
    }

    print_stats("unsafe", &timetable, AMOUNT_OF_THREADS, AMOUNT_OF_MONEY);
}
