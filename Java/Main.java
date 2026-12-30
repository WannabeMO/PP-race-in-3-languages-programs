package Java;

import java.util.concurrent.CyclicBarrier;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;


public class Main{

    public static void main(String[] args) throws InterruptedException {
        int threadCount = 100;
        int expectedAmount = threadCount;

        Unsafe(threadCount, expectedAmount);
        Mutex(threadCount, expectedAmount);
        Confinement(threadCount, expectedAmount);
       
    }
    public static void Confinement(int threadCount, int expectedAmount) throws InterruptedException{
        double startTime = System.nanoTime();
        Bank bank = new Bank();
        int[] depositAmounts = new int[threadCount];

         //Collection of threads called es
        ExecutorService es = Executors.newCachedThreadPool();

        //Create threads and put in array with the bank. Then runs them
        for(int i = 0; i < threadCount; i++){
            es.execute(new Confinement(depositAmounts, i));
        } 

        //no new tasks will be accepted
        es.shutdown();

        //waits for threads in es, will wait max 1 minute. will cast exeption if reached
        es.awaitTermination(1, TimeUnit.MINUTES);

        for(int i = 0; i < threadCount; i++){
            bank.amount += depositAmounts[i]; 
        }
        double endTime = System.nanoTime();
        double executionTime = (endTime - startTime) / 1000000;
        System.out.println("\nCONFINEMENT \n"  +threadCount +" threads tried to deposit 1kr in the bank account. \n" + bank.amount + "kr is in the balance, there should be " + expectedAmount+ "kr.\nExecution time: " + executionTime + "ms");

    }


    public static void Mutex(int threadCount, int expectedAmount) throws InterruptedException{
       
       double startTime = System.nanoTime();

        //Create a bank
        Bank bank = new Bank();

        CyclicBarrier barrier = new CyclicBarrier(threadCount);

        //Collection of threads called es
        ExecutorService es = Executors.newCachedThreadPool();

        //Create threads and put in array with the bank. Then runs them
        for(int i = 0; i < threadCount; i++){
            es.execute(new Unsafe(bank, barrier));
        } 
        //no new tasks will be accepted
        es.shutdown();

        //waits for threads in es, will wait max 1 minute. will cast exeption if reached
        es.awaitTermination(1, TimeUnit.MINUTES);

        double endTime = System.nanoTime();
        double executionTime = (endTime - startTime) / 1000000;
        System.out.println("\nMUTEX \n"  +threadCount +" threads tried to deposit 1kr in the bank account. \n" + bank.amount + "kr is in the balance, there should be " + expectedAmount+ "kr.\nExecution time: " + executionTime + "ms");

    }

    public static void Unsafe(int threadCount, int expectedAmount) throws InterruptedException{
        
        double startTime = System.nanoTime();
        //Create a bank
        Bank bank = new Bank();

        CyclicBarrier barrier = new CyclicBarrier(threadCount);
        
        //Collection of threads called es
        ExecutorService es = Executors.newCachedThreadPool();

        //Create 100 actors and put in array with the bank. Then runs them
        for(int i = 0; i < threadCount; i++){
            es.execute(new Mutex(bank, barrier));
        } 
        //no new tasks will be accepted
        es.shutdown();

        //waits for threads in es, will wait max 1 minute. will cast exeption if reached
        es.awaitTermination(1, TimeUnit.MINUTES);

        double endTime = System.nanoTime();
        double executionTime = (endTime - startTime) / 1000000;
        System.out.println("UNSAFE \n"  +threadCount +" threads tried to deposit 1kr in the bank account. \n" + bank.amount + "kr is in the balance, there should be " + expectedAmount+ "kr.\nExecution time: " + executionTime + "ms");


    }
}
