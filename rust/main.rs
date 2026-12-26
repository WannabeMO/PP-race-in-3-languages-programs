use std::thread;
use std::time::Instant;

const AMOUNT_OF_THREADS: u64 = 1000;
const AMOUNT_OF_MONEY: u64 = 1;

fn main() {
    let mut money: u64 = 0;
    let mut threads = Vec::new();

    println!("start");
    let now = Instant::now();

    for _i in 0..AMOUNT_OF_THREADS {
        threads.push(thread::spawn(|| {
            money += AMOUNT_OF_MONEY;
        }));
    }

    for thread in threads {
        thread.join().unwrap();
    }

    let elapsed_time = now.elapsed();

    println!("end");
    println!("Running it took {:?} seconds.", elapsed_time);
    println!("Final amount: {:?}", money);
}
