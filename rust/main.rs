use std::time::Instant;

fn main() {
    println!("start");
    let now = Instant::now();

    do_something();
    
    let elapsed_time = now.elapsed();
    println!("end");
    println!("Running it took {:?} seconds.", elapsed_time);
}

fn do_something() {
    let mut v = Vec::new();
    for i in 0..1000000 {
        v.push(i);
    }
}