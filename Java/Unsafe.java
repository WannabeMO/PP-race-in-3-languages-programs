package Java;
import java.lang.Thread;
import java.util.concurrent.BrokenBarrierException;
import java.util.concurrent.CyclicBarrier;

public class Unsafe extends Thread{
    public Bank bank;
    public CyclicBarrier barrier;

    public Unsafe(Bank bank, CyclicBarrier barrier){
        this.bank = bank;
        this.barrier = barrier;
    }

    //This is the deposit method it runs when starting thread 

    public void run() {
        int balance = bank.amount;
        try {
            barrier.await();
        } catch (InterruptedException | BrokenBarrierException e) {
            e.printStackTrace();
        }
        bank.amount = balance + 1;

    }
}
