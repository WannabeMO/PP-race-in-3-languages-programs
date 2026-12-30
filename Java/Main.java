package Java;

import java.util.Locale;
import java.util.concurrent.CyclicBarrier;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;


public class Main{

    public static void main(String[] args) throws InterruptedException {
        int threadCount = 100;
        Locale.setDefault(Locale.ROOT); //decimal point in the printed numbers, like Go

        //-variant <name> (or just <name>) picks what to run, "main" runs all of them
        //-runs <N> runs each one N times, more than 1 is a stress run
        String variant = "main";
        int runs = 1;

        for(int i = 0; i < args.length; i++){
            if(args[i].equals("-runs") && i + 1 < args.length){
                runs = Integer.parseInt(args[++i]);
            } else if(!args[i].equals("-variant")){
                variant = args[i];
            }
        }

        if(runs < 1){
            System.out.println("-runs must be at least 1");
            return;
        }

        switch (variant) {
            case "main" -> {
                stress("unsafe", threadCount, runs);
                stress("mutex", threadCount, runs);
                stress("confinement", threadCount, runs);
            }
            case "unsafe", "mutex", "confinement" -> stress(variant, threadCount, runs);
            default -> System.out.println("Unknown variant: " + variant + " (use main, unsafe, mutex or confinement)");
        }
    }

    //Runs one variant the given number of times and prints what was missed.
    //The time includes creating the bank and the threads
    public static void stress(String variant, int threadCount, int runs) throws InterruptedException{
        int expectedAmount = threadCount;
        int balance = 0;
        long missed = 0;
        int runsWithMiss = 0;
        int mostMissed = 0;
        double totalTime = 0;

        for(int run = 0; run < runs; run++){
            double startTime = System.nanoTime();

            balance = switch (variant) {
                case "unsafe" -> Unsafe(threadCount);
                case "mutex" -> Mutex(threadCount);
                default -> Confinement(threadCount);
            };

            totalTime += (System.nanoTime() - startTime) / 1000000;

            int missedThisRun = expectedAmount - balance;
            missed += missedThisRun;
            if(missedThisRun > 0){
                runsWithMiss++;
            }
            mostMissed = Math.max(mostMissed, missedThisRun);
        }

        System.out.println("\n" + variant.toUpperCase());

        if(runs == 1){
            System.out.println(threadCount + " threads tried to deposit 1kr in the bank account. \n" + balance + "kr is in the balance, there should be " + expectedAmount + "kr. \nThis approach has missed " + missed + " times, this took " + (long) totalTime + " ms");
        } else {
            long deposits = (long) runs * threadCount;
            System.out.printf("%-15s %d%n", "runs", runs);
            System.out.printf("%-15s %d per run%n", "threads", threadCount);
            System.out.printf("%-15s %d of %d deposits (%.2f%%)%n", "missed", missed, deposits, 100.0 * missed / deposits);
            System.out.printf("%-15s %d of %d (%.1f%%)%n", "runs with miss", runsWithMiss, runs, 100.0 * runsWithMiss / runs);
            System.out.printf("%-15s %d in one run%n", "most missed", mostMissed);
            System.out.printf("%-15s %.3f ms per run on average, %.3f ms in total%n", "time", totalTime / runs, totalTime);
        }
    }

    //Every thread writes only to its own slot, so no memory is shared between writers.
    //The slots are added up after all threads are done
    public static int Confinement(int threadCount) throws InterruptedException{
        Bank bank = new Bank();
        int[] depositAmounts = new int[threadCount];

        //Thread pool called es. It creates new threads as they are needed
        ExecutorService es = Executors.newCachedThreadPool();

        //Creates one task per deposit and hands it to the pool, which runs it
        for(int i = 0; i < threadCount; i++){
            es.execute(new Confinement(depositAmounts, i));
        }

        //no new tasks will be accepted
        es.shutdown();

        //waits for the threads in es to finish, max 1 minute. Returns false (no exception) if time runs out
        es.awaitTermination(1, TimeUnit.MINUTES);

        for(int i = 0; i < threadCount; i++){
            bank.amount += depositAmounts[i];
        }
        return bank.amount;
    }


    //All threads share the bank, but a lock lets only one deposit at a time
    public static int Mutex(int threadCount) throws InterruptedException{

        //Create a bank
        Bank bank = new Bank();

        CyclicBarrier barrier = new CyclicBarrier(threadCount);

        //Thread pool called es. It creates new threads as they are needed
        ExecutorService es = Executors.newCachedThreadPool();

        //Creates one task per deposit and hands it to the pool, which runs it
        for(int i = 0; i < threadCount; i++){
            es.execute(new Mutex(bank, barrier));
        }
        //no new tasks will be accepted
        es.shutdown();

        //waits for the threads in es to finish, max 1 minute. Returns false (no exception) if time runs out
        es.awaitTermination(1, TimeUnit.MINUTES);

        return bank.amount;
    }

    //All threads share the bank without a lock, so deposits get lost
    public static int Unsafe(int threadCount) throws InterruptedException{

        //Create a bank
        Bank bank = new Bank();

        CyclicBarrier barrier = new CyclicBarrier(threadCount);

        //Thread pool called es. It creates new threads as they are needed
        ExecutorService es = Executors.newCachedThreadPool();

        //Creates one task per deposit and hands it to the pool, which runs it
        for(int i = 0; i < threadCount; i++){
            es.execute(new Unsafe(bank, barrier));
        }
        //no new tasks will be accepted
        es.shutdown();

        //waits for the threads in es to finish, max 1 minute. Returns false (no exception) if time runs out
        es.awaitTermination(1, TimeUnit.MINUTES);

        return bank.amount;
    }
}
