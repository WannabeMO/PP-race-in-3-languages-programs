package Java;
import java.lang.Thread;
import java.util.concurrent.BrokenBarrierException;
import java.util.concurrent.CyclicBarrier;

//One deposit without any synchronization
public class Unsafe extends Thread{
    public Bank bank;
    public CyclicBarrier barrier;

    public Unsafe(Bank bank, CyclicBarrier barrier){
        this.bank = bank;
        this.barrier = barrier;
    }

    //The deposit: read the balance, then write balance + 1. Nothing stops other threads in between

    public void run() {
        int balance = bank.amount;
        //The barrier makes every thread read before any thread writes,
        //so the lost deposits show up in every run
        try {
            barrier.await();
        } catch (InterruptedException | BrokenBarrierException e) {
            e.printStackTrace();
        }
        bank.amount = balance + 1;

    }
}
