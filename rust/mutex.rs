use std::env;
use std::sync::{Arc, Mutex};
use std::thread;
use std::time::{Duration, Instant};

const AMOUNT_OF_THREADS: u64 = 1000;
const AMOUNT_OF_MONEY: u64 = 1;

struct TimeTable {
    elapsed_times: Vec<Duration>,
    moneys: Vec<u64>,
}

fn main() {
    let args: Vec<String> = env::args().collect();
    let amount_of_runs: u64 = args[1].parse().expect("Expected whole number");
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
            threads.push(thread::spawn(move || {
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

    let total: Duration = timetable.elapsed_times.iter().sum();
    let avg = total / amount_of_runs as u32;
    println!("average time: {:?}", avg);

    let avg = timetable.moneys.iter().sum::<u64>() / amount_of_runs;
    println!("average MONEY: {:?}", avg)
}
