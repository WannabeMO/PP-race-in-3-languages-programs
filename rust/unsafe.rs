use std::env;
use std::sync::{Arc, Barrier};
use std::thread::{self};
use std::time::Instant;

mod stats;
use stats::{print_stats, TimeTable};

// The deposit without any synchronisation, in two variants, as in Go and Java:
// - unsafe: the loss is left to chance. 100 threads deposit at once, with
//   nothing between the read and the write.
// - barrier: the loss is forced. 2 threads wait at a barrier between their
//   read and their write, so both read the old balance and one deposit is
//   lost on every run.
const AMOUNT_OF_MONEY: u64 = 1;

fn main() {
    // The number of runs is the first command-line argument (mise passes
    // --runs), and the variant is the second: unsafe (the default) or barrier.
    let args: Vec<String> = env::args().collect();
    let amount_of_runs: u64 = args[1].parse().expect("Expected whole number");
    let variant = args.get(2).map(String::as_str).unwrap_or("unsafe");
    let with_barrier = match variant {
        "unsafe" => false,
        "barrier" => true,
        _ => panic!("Unknown variant {}: use unsafe or barrier", variant),
    };
    let amount_of_threads: u64 = if with_barrier { 2 } else { 100 };

    // The start gate: no thread deposits until all of them have reached it.
    // Arc lets every thread own a handle to the same barrier. A Rust Barrier
    // resets itself when it opens, so the one barrier is reused in every run.
    let start = Arc::new(Barrier::new(amount_of_threads as usize));
    // In the barrier variant, a second barrier between the read and the write.
    let between = with_barrier.then(|| Arc::new(Barrier::new(amount_of_threads as usize)));
    // The time and the final balance of every run, for print_stats.
    let mut timetable = TimeTable {
        elapsed_times: Vec::new(),
        balances: Vec::new(),
    };

    for _j in 0..amount_of_runs {
        // The balance. The borrow checker would refuse to let several threads
        // write it (see main.rs), so each thread gets its address as a plain
        // number instead: a raw pointer cannot be sent to another thread, a usize can.
        let mut money: u64 = 0;
        let addr = &mut money as *mut u64 as usize;
        let mut threads = Vec::new();
        let now = Instant::now();

        for _i in 0..amount_of_threads {
            let start = Arc::clone(&start);
            let between = between.clone();
            threads.push(thread::spawn(move || {
                let ptr = addr as *mut u64;
                start.wait(); // the start gate: every thread deposits at once
                // The deposit: read the balance and write it back plus 1 kr.
                // Nothing orders one thread's write before another's read, so
                // this is a data race, which Rust calls undefined behaviour. It
                // compiles only because unsafe turns the compiler's checks off.
                // The read and the write are two statements so that the barrier
                // can stand between them; *ptr += 1 is the same read-modify-write.
                unsafe {
                    let balance = *ptr; // read
                    if let Some(between) = &between {
                        between.wait(); // both threads have read before either one writes
                    }
                    *ptr = balance + AMOUNT_OF_MONEY; // write
                }
            }));
        }

        // Wait for every thread to finish (like wg.Wait() in Go), so that all
        // deposits are done before the balance is read.
        for thread in threads {
            thread.join().unwrap();
        }

        let elapsed_time = now.elapsed();

        timetable.elapsed_times.push(elapsed_time);
        timetable.balances.push(money);
    }

    print_stats(variant, &timetable, amount_of_threads, AMOUNT_OF_MONEY);
}
