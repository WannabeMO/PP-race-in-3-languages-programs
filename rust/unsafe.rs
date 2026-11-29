use std::thread;
use std::time::Instant;

const AMOUNT_OF_THREADS: u64 = 1000;

fn main() {
    unsafe {
        let mut money: u64 = 0;
        println!("start");
        let now = Instant::now();

        for _i in 0..AMOUNT_OF_THREADS {
            thread::spawn(|| add_money(&mut money, 1));
        }

        let elapsed_time = now.elapsed();

        println!("end");
        println!("Running it took {:?} seconds.", elapsed_time);
        println!("Final value {:?}", money);
    }
}

fn add_money(money: &mut u64, amount: u64) {
    *money += amount;
}
