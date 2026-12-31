package Java;
import java.util.concurrent.BrokenBarrierException;
import java.util.concurrent.CyclicBarrier;

//One deposit using confinement: each thread owns one slot in the array,
//so two threads never write to the same memory and no lock is needed
public class Confinement extends Thread{

    public int[] depositAmounts;
    public int i;
    public CyclicBarrier start;
    
    public Confinement(int[] depositAmounts, int i, CyclicBarrier start){

        this.depositAmounts = depositAmounts;
        this.i = i;
        this.start = start;
    }

    //Deposits 1kr in this thread's own slot
    public void run(){
        try {
            //The start gate: wait until every thread has arrived here
            start.await();
        } catch (InterruptedException | BrokenBarrierException e) {
            e.printStackTrace();
            return;
        }

        depositAmounts[i] = 1;
    }

}

