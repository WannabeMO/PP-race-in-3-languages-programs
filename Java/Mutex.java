package Java;
import java.lang.Thread;

public class Mutex extends Thread{
    public Bank bank;

    //This is the mutexlock object. The static keyword makes it a shared piece of memory between all instances of this class 
    public static Object mutex = new Object();

    public Mutex(Bank bank){
        this.bank = bank;

    }

    //This is the deposit method it runs when starting thread 
    public void run() {

        //The syncrhonized keyword is what locks the mutexlock
        synchronized(mutex){
            int balance = bank.amount;
        
            
            bank.amount = balance + 1;
            //When the synchronized block ends, the mutexlock is unlocked

        }

    }
}
