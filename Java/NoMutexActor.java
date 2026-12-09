package Java;
import java.lang.Thread;

public class NoMutexActor extends Thread{
    public Bank bank;

    public NoMutexActor(Bank bank){
        this.bank = bank;
    }

    //This is the deposit method it runs when starting thread 

    public void run() {
        int balance = bank.amount;
        try {
            Thread.sleep(1000);
        } catch (InterruptedException e) {
            e.printStackTrace();
        }
        bank.amount = balance + 10;

    }
}
