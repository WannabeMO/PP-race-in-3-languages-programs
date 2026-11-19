package Java;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;

public class Main{

    public static void main(String[] args) throws InterruptedException {
        //Create a bank
        Bank bank = new Bank();
        int threadCount = 2;
        int expectedAmount = threadCount * 10;

        //Collection of threads called es
        ExecutorService es = Executors.newCachedThreadPool();

        //Create 100 actors and put in array with the bank. Then runs them
        for(int i = 0; i < threadCount; i++){
            es.execute(new Actor(bank));
        } 
        //no new tasks will be accepted
        es.shutdown();

        //waits for threads in es, will wait max 1 minute. will cast exeption if reached
        es.awaitTermination(1, TimeUnit.MINUTES);

        System.out.println(threadCount +" threads tried to deposit 10kr in the bank account. " + bank.amount + "kr is in the balance, there should be " + expectedAmount+ "kr.");
    }
}
