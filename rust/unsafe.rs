use std::sync::{Arc, Barrier};
use std::thread::{self};
use std::time::Instant;

const AMOUNT_OF_THREADS: u64 = 10000;
const AMOUNT_OF_MONEY: u64 = 1;

fn main() {
    let mut money: u64 = 0;
    let addr = &mut money as *mut u64 as usize;
    let mut threads = Vec::new();
    let barrier = Arc::new(Barrier::new(AMOUNT_OF_THREADS as usize));

    println!("start");
    let now = Instant::now();

    for _i in 0..AMOUNT_OF_THREADS {
        let barrier = Arc::clone(&barrier);
        threads.push(thread::spawn(move || {
            let ptr = addr as *mut u64;
            barrier.wait();
            unsafe { *ptr += AMOUNT_OF_MONEY }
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
