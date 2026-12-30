package Java;

//One deposit using confinement: each thread owns one slot in the array,
//so two threads never write to the same memory and no lock is needed
public class Confinement extends Thread{

    public int[] depositAmounts;
    public int i;
    
    public Confinement(int[] depositAmounts, int i){

        this.depositAmounts = depositAmounts;
        this.i = i;
    }

    //Deposits 1kr in this thread's own slot
    public void run(){

        depositAmounts[i] = 1;
    }

}

