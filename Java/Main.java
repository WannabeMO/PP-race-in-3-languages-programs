package Java;

import java.util.Locale;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.CyclicBarrier;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;


public class Main{

    public static void main(String[] args) throws InterruptedException {
        Locale.setDefault(Locale.ROOT); //decimal point in the printed numbers, like Go

        //-variant <name> (or just <name>) picks what to run, "all" runs all of them
        //-runs <N> runs each one N times, more than 1 is a stress run
        String variant = "all";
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
            case "all" -> {
                for(String v : new String[]{"unsafe", "barrier", "mutex", "confinement"}){
                    stress(v, threadsFor(v), runs);
                }
            }
            case "unsafe", "barrier", "mutex", "confinement" -> stress(variant, threadsFor(variant), runs);
            default -> System.out.println("Unknown variant: " + variant + " (use unsafe, barrier, mutex, confinement or all)");
        }
    }

    //The shared parameters: every thread deposits 1 kr. The barrier variant forces
    //the loss with 2 threads; the others use 100, so unsafe leaves the loss to chance
    public static int threadsFor(String variant){
        return variant.equals("barrier") ? 2 : 100;
    }

    //Runs one variant the given number of times and prints how many deposits were lost.
    //The time includes creating the bank and the threads
    public static void stress(String variant, int threadCount, int runs) throws InterruptedException{
        int expectedAmount = threadCount;
        int balance = 0;
        long lost = 0;
        int runsWithLoss = 0;
        int mostLost = 0;
        double totalTime = 0;

        for(int run = 0; run < runs; run++){
            double startTime = System.nanoTime();

            balance = switch (variant) {
                case "unsafe" -> Unsafe(threadCount, false);
                case "barrier" -> Unsafe(threadCount, true);
                case "mutex" -> Mutex(threadCount);
                default -> Confinement(threadCount);
            };

            totalTime += (System.nanoTime() - startTime) / 1000000;

            int lostThisRun = expectedAmount - balance;
            lost += lostThisRun;
            if(lostThisRun > 0){
                runsWithLoss++;
            }
            mostLost = Math.max(mostLost, lostThisRun);
        }

        System.out.println("\n" + variant.toUpperCase());

        if(runs == 1){
            System.out.println(threadCount + " threads tried to deposit 1kr in the bank account. \n" + balance + "kr is in the balance, there should be " + expectedAmount + "kr. \nThis approach lost " + lost + " of " + expectedAmount + " deposits, this took " + (long) totalTime + " ms");
        } else {
            long deposits = (long) runs * threadCount;
            System.out.printf("%-15s %d%n", "runs", runs);
            System.out.printf("%-15s %d per run%n", "threads", threadCount);
            System.out.printf("%-15s %d of %d deposits (%.2f%%)%n", "lost", lost, deposits, 100.0 * lost / deposits);
            System.out.printf("%-15s %d of %d (%.1f%%)%n", "runs with loss", runsWithLoss, runs, 100.0 * runsWithLoss / runs);
            System.out.printf("%-15s %d in one run%n", "most lost", mostLost);
            System.out.printf("%-15s %.3f ms per run on average, %.3f ms in total%n", "time", totalTime / runs, totalTime);
        }
    }

    //Confinement: Every thread writes only to its own slot, so no memory is shared between writers.
    //The slots are added up after all threads are done
    public static int Confinement(int threadCount) throws InterruptedException{
        Bank bank = new Bank();
        int[] depositAmounts = new int[threadCount];
        CountDownLatch start = new CountDownLatch(1);

        //Thread pool called es. It creates new threads as they are needed
        ExecutorService es = Executors.newCachedThreadPool();

        //Creates one task per deposit and hands it to the pool, which runs it
        for(int i = 0; i < threadCount; i++){
            es.execute(new Confinement(depositAmounts, i, start));
        }
        //Opens the start gate: every thread deposits at once
        start.countDown();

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

        Bank bank = new Bank();
        CountDownLatch start = new CountDownLatch(1);

        //Thread pool called es. It creates new threads as they are needed
        ExecutorService es = Executors.newCachedThreadPool();

        //Creates one task per deposit and hands it to the pool, which runs it
        for(int i = 0; i < threadCount; i++){
            es.execute(new Mutex(bank, start));
        }
        //Opens the start gate: every thread deposits at once
        start.countDown();
        //no new tasks will be accepted
        es.shutdown();

        //waits for the threads in es to finish, max 1 minute. Returns false (no exception) if time runs out
        es.awaitTermination(1, TimeUnit.MINUTES);

        return bank.amount;
    }

    //All threads share the bank without a lock or confinement.
    //With withBarrier, the threads wait at a barrier between their read and their write
    public static int Unsafe(int threadCount, boolean withBarrier) throws InterruptedException{

        Bank bank = new Bank();
        CountDownLatch start = new CountDownLatch(1);
        CyclicBarrier barrier = withBarrier ? new CyclicBarrier(threadCount) : null;

        //Thread pool called es. It creates new threads as they are needed
        ExecutorService es = Executors.newCachedThreadPool();

        //Creates one task per deposit and hands it to the pool, which runs it
        for(int i = 0; i < threadCount; i++){
            es.execute(new Unsafe(bank, start, barrier));
        }
        //Opens the start gate: every thread deposits at once
        start.countDown();
        //no new tasks will be accepted
        es.shutdown();

        //waits for the threads in es to finish, max 1 minute. Returns false (no exception) if time runs out
        es.awaitTermination(1, TimeUnit.MINUTES);

        return bank.amount;
    }
}
