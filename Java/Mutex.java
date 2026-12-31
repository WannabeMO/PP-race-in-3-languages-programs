package Java;
import java.lang.Thread;
import java.util.concurrent.BrokenBarrierException;
import java.util.concurrent.CyclicBarrier;

public class Mutex extends Thread{
    public Bank bank;
    public CyclicBarrier start;

    //This is the mutexlock object. The static keyword makes it a shared piece of memory between all instances of this class 
    public static Object mutex = new Object();

    public Mutex(Bank bank, CyclicBarrier start){
        this.bank = bank;
        this.start = start;
    }

    //This is the deposit method it runs when starting thread 
    public void run() {
        try {
            //The start gate: wait until every thread has arrived here
            start.await();
        } catch (InterruptedException | BrokenBarrierException e) {
            e.printStackTrace();
            return;
        }

        //The syncrhonized keyword is what locks the mutexlock
        synchronized(mutex){
            int balance = bank.amount;
        
            
            bank.amount = balance + 1;
            //When the synchronized block ends, the mutexlock is unlocked

        }

    }
}
