use std::env;
use std::sync::{Arc, Barrier, Mutex};
use std::thread;
use std::time::Instant;

mod stats;
use stats::{print_stats, TimeTable};

const AMOUNT_OF_THREADS: u64 = 100;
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
        let money = Arc::new(Mutex::new(0));
        let mut threads = Vec::new();
        let now = Instant::now();

        for _i in 0..AMOUNT_OF_THREADS {
            let money = Arc::clone(&money);
            let barrier = Arc::clone(&barrier);
            threads.push(thread::spawn(move || {
                barrier.wait(); // the start gate: every thread deposits at once
                let mut money = money.lock().unwrap();
                *money += AMOUNT_OF_MONEY;
            }));
        }

        for thread in threads {
            thread.join().unwrap();
        }

        let elapsed_time = now.elapsed();

        timetable.elapsed_times.push(elapsed_time);
        timetable.moneys.push(*money.lock().unwrap());
    }

    print_stats(&timetable, AMOUNT_OF_THREADS, AMOUNT_OF_MONEY);
}
