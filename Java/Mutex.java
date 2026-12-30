package Java;
import java.lang.Thread;
import java.util.concurrent.BrokenBarrierException;
import java.util.concurrent.CyclicBarrier;

//One deposit protected by a lock (mutex)
public class Mutex extends Thread{
    public Bank bank;
    public  CyclicBarrier barrier;

    //This is the mutex lock object. static means all instances of this class share the same lock
    public static Object mutex = new Object();

    //The barrier is not used here. Waiting at it while holding the lock would deadlock
    public Mutex(Bank bank, CyclicBarrier barrier){
        this.bank = bank;
        this.barrier = barrier;
    }

    //This is the deposit method it runs when starting thread 
    public void run() {

        //synchronized takes the lock, so only one thread at a time can read and write the balance
        synchronized(mutex){
            int balance = bank.amount;
            //Uncomment to make each thread hold the lock for 1 second
            // try {
            //     Thread.sleep(1000);;
            // } catch (InterruptedException e) {
            //     e.printStackTrace();
            // }
            
            bank.amount = balance + 1;
            //When the synchronized block ends, the lock is released

        }

    }
}
