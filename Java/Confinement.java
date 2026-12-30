package Java;

public class Confinement extends Thread{

    public int[] depositAmounts;
    public int i;
    
    public Confinement(int[] depositAmounts, int i){

        this.depositAmounts = depositAmounts;
        this.i = i;
    }

    public void run(){

        depositAmounts[i] = 1;
    }

}

