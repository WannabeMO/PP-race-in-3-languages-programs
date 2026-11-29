use std::thread;
use std::time::Instant;

static mut money:u64 = 0;

const AMOUNT_OF_THREADS:u64 = 100;

fn main() {
    println!("start");
    let now = Instant::now();
    

    for i in 0 .. AMOUNT_OF_THREADS {
        thread::spawn(|| add_money(1)).join().unwrap();
    }
    
    let elapsed_time = now.elapsed();
    
    println!("end");
    println!("Running it took {:?} seconds.", elapsed_time);
    unsafe {
        println!("Final value {:?}", money);
    }
}

fn add_money(amount: u64) {
    unsafe {
        money += amount;
    }
}