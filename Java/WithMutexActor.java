package Java;
import java.lang.Thread;

public class WithMutexActor extends Thread{
    public Bank bank;

    //This is the mutexlock object. The static keyword makes it a shared piece of memory between all instances of this class 
    public static Object mutex = new Object();

    public WithMutexActor(Bank bank){
        this.bank = bank;
    }

    //This is the deposit method it runs when starting thread 
    public void run() {

        //The syncrhonized keyword is what locks the mutexlock
        synchronized(mutex){
            int balance = bank.amount;
            try {
                Thread.sleep(1000);
            } catch (InterruptedException e) {
                e.printStackTrace();
            }
            bank.amount = balance + 10;
            //When the synchronized block ends, the mutexlock is unlocked

        }

    }
}
