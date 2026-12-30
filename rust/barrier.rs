use std::env;
use std::sync::{Arc, Barrier};
use std::thread::{self};
use std::time::Instant;

mod stats;
use stats::{print_stats, TimeTable};

// The forced loss: 2 threads wait at a barrier between their read and their
// write, so both read the old balance and one deposit is lost on every run.
// (unsafe.rs leaves the loss to chance with 100 threads.)
const AMOUNT_OF_THREADS: u64 = 2;
const AMOUNT_OF_MONEY: u64 = 1;

fn main() {
    let args: Vec<String> = env::args().collect();
    let amount_of_runs: u64 = args[1].parse().expect("Expected whole number");
    let barrier = Arc::new(Barrier::new(AMOUNT_OF_THREADS as usize));
    let mut timetable = TimeTable {
        elapsed_times: Vec::new(),
        moneys: Vec::new(),
    };

    for _j in 0..amount_of_runs {
        let mut money: u64 = 0;
        let addr = &mut money as *mut u64 as usize;
        let mut threads = Vec::new();
        let now = Instant::now();

        for _i in 0..AMOUNT_OF_THREADS {
            let barrier = Arc::clone(&barrier);
            threads.push(thread::spawn(move || {
                let ptr = addr as *mut u64;
                unsafe {
                    let balance = *ptr; // read
                    barrier.wait(); // both threads have read before either one writes
                    *ptr = balance + AMOUNT_OF_MONEY; // write
                }
            }));
        }

        for thread in threads {
            thread.join().unwrap();
        }

        let elapsed_time = now.elapsed();

        timetable.elapsed_times.push(elapsed_time);
        timetable.moneys.push(money);
    }

    print_stats(&timetable, AMOUNT_OF_THREADS, AMOUNT_OF_MONEY);
}
