// The program the borrow checker refuses: 100 threads deposit into the same
// balance with no lock and no unsafe. It does not compile, on purpose:
// mise run rust:run main shows the errors. unsafe.rs and mutex.rs are the two
// ways around them.
use std::env;
use std::thread;
use std::time::{Duration, Instant};

const AMOUNT_OF_THREADS: u64 = 100;
const AMOUNT_OF_MONEY: u64 = 1;

struct TimeTable {
    elapsed_times: Vec<Duration>,
    balances: Vec<u64>,
}

fn main() {
    // The number of runs is the first command-line argument (mise passes --runs).
    let args: Vec<String> = env::args().collect();
    let amount_of_runs: u64 = args[1].parse().expect("Expected whole number");
    let mut timetable = TimeTable {
        elapsed_times: Vec::new(),
        balances: Vec::new(),
    };

    for _j in 0..amount_of_runs {
        // The balance. It belongs to main, on main's stack.
        let mut money: u64 = 0;
        let mut threads = Vec::new();
        let now = Instant::now();

        for _i in 0..AMOUNT_OF_THREADS {
            // Each closure borrows money mutably. The compiler refuses this:
            // the thread may outlive main's money (E0373), and 100 mutable
            // borrows at once break the rule of one mutable borrow (E0499).
            threads.push(thread::spawn(|| {
                money += AMOUNT_OF_MONEY;
            }));
        }

        for thread in threads {
            thread.join().unwrap();
        }

        let elapsed_time = now.elapsed();

        timetable.elapsed_times.push(elapsed_time);
        // Reading money while the threads still borrow it is refused too (E0503).
        timetable.balances.push(money);
    }

    let total: Duration = timetable.elapsed_times.iter().sum();
    let avg = total / amount_of_runs as u32;
    println!("average time: {:?}", avg);

    let avg = timetable.balances.iter().sum::<u64>() / amount_of_runs;
    println!("average MONEY: {:?}", avg)
}
