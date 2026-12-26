use std::sync::{Arc, Mutex};
use std::thread;
use std::time::Instant;

const AMOUNT_OF_THREADS: u64 = 1000;
const AMOUNT_OF_MONEY: u64 = 1;

fn main() {
    let money = Arc::new(Mutex::new(0));
    let mut threads = Vec::new();

    println!("start");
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

    println!("end");
    println!("Running it took {:?}.", elapsed_time);
    let money = *money.lock().unwrap();
    println!("Final amount: {:?}", money);
}
