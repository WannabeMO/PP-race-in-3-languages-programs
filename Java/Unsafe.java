package Java;
import java.lang.Thread;
import java.util.concurrent.BrokenBarrierException;
import java.util.concurrent.CyclicBarrier;

//One deposit without any synchronization
public class Unsafe extends Thread{
    public Bank bank;
    public CyclicBarrier start;
    public CyclicBarrier barrier;

    //barrier is null in the unsafe variant, where a loss is left to chance,
    //and a CyclicBarrier(2) in the barrier variant, which forces the loss
    public Unsafe(Bank bank, CyclicBarrier start, CyclicBarrier barrier){
        this.bank = bank;
        this.start = start;
        this.barrier = barrier;
    }

    //The deposit: read the balance, then write balance + 1. Nothing stops other threads in between
    public void run() {
        try {
            //The start gate: wait until every thread has arrived here
            start.await();

            int balance = bank.amount;
            //The barrier makes both threads read before either one writes, so one deposit is lost
            if(barrier != null){
                barrier.await();
            }
            bank.amount = balance + 1;
        } catch (InterruptedException | BrokenBarrierException e) {
            e.printStackTrace();
        }
    }
}
